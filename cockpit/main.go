package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	home, _ := os.UserHomeDir()
	defaultBoard := os.Getenv("BACKLOG_CWD")
	if defaultBoard == "" {
		defaultBoard = filepath.Join(home, "Code", "tasks")
	}

	// Parse CLI flags, falling back to config.jsonc values when unset
	boardDir := flag.String("board", defaultBoard, "Backlog.md board directory")
	configPath := flag.String("config", os.Getenv("BACKLOG_MD_CONFIG"), "Path to plugin config.jsonc")
	port := flag.Int("port", 0, "Port to listen on (127.0.0.1)")
	shepherdURL := flag.String("shepherd-url", "", "Optional PR Shepherd base URL (e.g. http://127.0.0.1:7790)")
	syncScript := flag.String("sync", os.Getenv("BACKLOG_MD_SYNC"), "Optional backlog-md-sync script path")
	pollSeconds := flag.Int("poll-seconds", 0, "Background PR poll interval in seconds (0 disables)")
	flag.Parse()

	cfg, err := LoadPluginConfig(*configPath)
	if err != nil {
		log.Fatalf("load config %s: %v", *configPath, err)
	}

	// Resolve effective port, shepherd URL, and poll interval
	listenPort := *port
	if listenPort == 0 {
		listenPort = cfg.Cockpit.Port
	}
	if listenPort == 0 {
		listenPort = 6421
	}
	effectiveShepherd := *shepherdURL
	if effectiveShepherd == "" {
		effectiveShepherd = cfg.Cockpit.ShepherdURL
	}
	pollInt := *pollSeconds
	if pollInt == 0 {
		pollInt = cfg.Cockpit.PollSeconds
	}
	if pollInt == 0 {
		pollInt = 120
	}

	// Start background PR poller and HTTP server
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	poller := NewPRPoller(cfg.GitHub.Accounts, effectiveShepherd)
	go runPollerLoop(ctx, poller, *boardDir, time.Duration(pollInt)*time.Second)

	staticFS, err := webDistFS()
	if err != nil {
		log.Fatalf("load embedded web assets: %v", err)
	}
	srv := NewServer(ServerOptions{
		BoardDir:   *boardDir,
		SyncScript: *syncScript,
		Poller:     poller,
		StaticFS:   staticFS,
	})

	addr := fmt.Sprintf("127.0.0.1:%d", listenPort)
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	log.Printf("backlog-cockpit listening on http://%s (board=%s)", addr, *boardDir)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

// runPollerLoop periodically refreshes PR statuses for open tasks.
func runPollerLoop(ctx context.Context, poller *PRPoller, boardDir string, interval time.Duration) {
	pollOnce := func() {
		tasks, err := LoadTasks(boardDir)
		if err != nil {
			return
		}
		poller.Refresh(ctx, tasks)
	}
	pollOnce()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			pollOnce()
		}
	}
}
