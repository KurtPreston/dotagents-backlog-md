package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Server serves the cockpit REST API and the embedded React frontend.
type Server struct {
	boardDir   string
	syncScript string
	poller     *PRPoller
	staticFS   fs.FS
	now        func() time.Time
}

// ServerOptions configures a new cockpit Server.
type ServerOptions struct {
	BoardDir   string
	SyncScript string
	Poller     *PRPoller
	StaticFS   fs.FS
}

// validTaskID prevents shell/flag injection when passing IDs to the backlog CLI.
var validTaskID = regexp.MustCompile(`^TASK-\d+(?:\.\d+)*$`)

// NewServer constructs a configured HTTP handler for the cockpit.
func NewServer(opts ServerOptions) *Server {
	return &Server{
		boardDir:   opts.BoardDir,
		syncScript: opts.SyncScript,
		poller:     opts.Poller,
		staticFS:   opts.StaticFS,
		now:        time.Now,
	}
}

// Handler returns the HTTP mux serving /api/* and the SPA static bundle.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/board", s.handleBoard)
	mux.HandleFunc("POST /api/refresh", s.handleRefresh)
	mux.HandleFunc("POST /api/tasks/{id}/status", s.handleSetStatus)

	// Serve embedded Vite build, falling back to index.html for unknown routes
	if s.staticFS != nil {
		fileServer := http.FileServer(http.FS(s.staticFS))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			p := strings.TrimPrefix(filepath.Clean(r.URL.Path), "/")
			if p == "" || p == "." {
				p = "index.html"
			}
			if _, err := fs.Stat(s.staticFS, p); err != nil {
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/"
				fileServer.ServeHTTP(w, r2)
				return
			}
			fileServer.ServeHTTP(w, r)
		})
	}
	return mux
}

// handleBoard returns the live board snapshot with dependency graph and cached PR status.
func (s *Server) handleBoard(w http.ResponseWriter, _ *http.Request) {
	tasks, err := LoadTasks(s.boardDir)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var prs map[string]PRInfo
	var prUpdated *time.Time
	if s.poller != nil {
		prs, prUpdated = s.poller.Snapshot()
	}
	snap := BuildBoard(tasks, prs, s.now().UTC())
	snap.BoardDir = s.boardDir
	snap.PRUpdated = prUpdated
	writeJSON(w, http.StatusOK, snap)
}

// handleRefresh triggers an immediate PR status refresh and returns the updated board.
func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	tasks, err := LoadTasks(s.boardDir)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if s.poller != nil {
		s.poller.Refresh(r.Context(), tasks)
	}
	s.handleBoard(w, r)
}

// handleSetStatus updates a task's status through the backlog CLI so metadata stays valid.
func (s *Server) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.ToUpper(r.PathValue("id"))
	if !validTaskID.MatchString(id) {
		writeJSONError(w, http.StatusBadRequest, "invalid task id")
		return
	}

	var body struct {
		Status  string `json:"status"`
		Summary string `json:"summary,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	if !isAllowedStatus(body.Status) {
		writeJSONError(w, http.StatusBadRequest, "status must be To Do, In Progress, Waiting, or Done")
		return
	}

	// Delegate the write to the backlog CLI, then sync in the background
	args := []string{"task", "edit", id, "-s", body.Status, "--plain"}
	if body.Status == "Done" && strings.TrimSpace(body.Summary) != "" {
		args = append(args, "--final-summary", strings.TrimSpace(body.Summary))
	}
	if err := s.runBacklog(r.Context(), args); err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	s.triggerSync()
	s.handleBoard(w, r)
}

// runBacklog executes the backlog CLI against the configured board directory.
func (s *Server) runBacklog(ctx context.Context, args []string) error {
	cmd := exec.CommandContext(ctx, "backlog", args...)
	cmd.Env = append(os.Environ(), "BACKLOG_CWD="+s.boardDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("backlog %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// triggerSync runs backlog-md-sync asynchronously when configured.
func (s *Server) triggerSync() {
	if s.syncScript == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, s.syncScript)
		cmd.Env = append(os.Environ(), "BACKLOG_CWD="+s.boardDir)
		_ = cmd.Run()
	}()
}

func isAllowedStatus(s string) bool {
	return s == "To Do" || s == "In Progress" || s == "Waiting" || s == "Done"
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
