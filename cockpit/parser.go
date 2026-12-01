package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Task is one Backlog.md task parsed from its markdown file.
type Task struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Status       string    `json:"status"`
	Priority     string    `json:"priority,omitempty"`
	Project      string    `json:"project,omitempty"`
	DueDate      string    `json:"dueDate,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Labels       []string  `json:"labels"`
	Dependencies []string  `json:"dependencies"`
	References   []string  `json:"references"`
	Ordinal      float64   `json:"ordinal,omitempty"`
	Description  string    `json:"description,omitempty"`
	Notes        string    `json:"notes,omitempty"`
	Summary      string    `json:"summary,omitempty"`
	FilePath     string    `json:"filePath"`
}

// prURLPattern extracts owner/repo/number from GitHub pull request URLs.
var prURLPattern = regexp.MustCompile(`^https://github\.com/([^/]+)/([^/]+)/pull/(\d+)(?:[/?#].*)?$`)

// LoadTasks reads every markdown task file from <board>/backlog/tasks.
func LoadTasks(boardDir string) ([]Task, error) {
	tasksDir := filepath.Join(boardDir, "backlog", "tasks")
	entries, err := os.ReadDir(tasksDir)
	if err != nil {
		return nil, fmt.Errorf("read tasks directory %s: %w", tasksDir, err)
	}

	// Parse each markdown file, skipping directories and non-task files
	tasks := make([]Task, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		fullPath := filepath.Join(tasksDir, entry.Name())
		task, err := ParseTaskFile(fullPath)
		if err != nil {
			continue
		}
		tasks = append(tasks, task)
	}

	// Sort deterministically by ID number, falling back to string order
	slices.SortFunc(tasks, func(a, b Task) int {
		return compareTaskID(a.ID, b.ID)
	})
	return tasks, nil
}

// ParseTaskFile reads and parses one Backlog.md markdown file.
func ParseTaskFile(path string) (Task, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Task{}, fmt.Errorf("read %s: %w", path, err)
	}
	task, err := ParseTaskMarkdown(string(raw), path)
	if err != nil {
		return Task{}, err
	}
	return task, nil
}

// ParseTaskMarkdown extracts frontmatter metadata and body sections from markdown text.
func ParseTaskMarkdown(content, path string) (Task, error) {
	front, body, ok := splitFrontmatter(content)
	if !ok {
		return Task{}, fmt.Errorf("missing YAML frontmatter in %s", path)
	}

	// Parse frontmatter lines into scalar and list fields
	task := Task{
		Labels:       []string{},
		Dependencies: []string{},
		References:   []string{},
		FilePath:     path,
	}
	applyFrontmatter(&task, front)
	if task.ID == "" {
		return Task{}, fmt.Errorf("missing task id in %s", path)
	}

	// Default UpdatedAt to CreatedAt when a task has never been edited
	if task.UpdatedAt.IsZero() {
		task.UpdatedAt = task.CreatedAt
	}

	// Extract description and notes from the markdown body
	task.Description = extractSection(body, "Description")
	task.Notes = extractSection(body, "Implementation Notes")
	task.Summary = latestSummaryLine(task.Notes, task.Description)
	return task, nil
}

// splitFrontmatter separates leading --- ... --- YAML from the markdown body.
func splitFrontmatter(content string) (string, string, bool) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return "", "", false
	}
	rest := content[4:]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(rest, "\n---") {
			return rest[:len(rest)-4], "", true
		}
		return "", "", false
	}
	return rest[:end], rest[end+5:], true
}

// applyFrontmatter parses Backlog.md's flat YAML frontmatter, including folded list items.
func applyFrontmatter(task *Task, front string) {
	lines := strings.Split(front, "\n")
	activeList := ""

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Handle YAML list entries belonging to the active list key
		if activeList != "" && strings.HasPrefix(line, "  - ") {
			item := strings.TrimSpace(strings.TrimPrefix(line, "  - "))
			if item == ">-" || item == ">" || item == "|-" || item == "|" {
				var parts []string
				for i+1 < len(lines) && strings.HasPrefix(lines[i+1], "    ") {
					i++
					parts = append(parts, strings.TrimSpace(lines[i]))
				}
				item = strings.Join(parts, " ")
			}
			appendListField(task, activeList, unquoteYAML(item))
			continue
		}

		// Parse top-level key: value pairs
		colon := strings.IndexByte(line, ':')
		if colon <= 0 || strings.HasPrefix(line, " ") {
			continue
		}
		key := strings.TrimSpace(line[:colon])
		val := strings.TrimSpace(line[colon+1:])
		activeList = ""

		if val == "" {
			if key == "labels" || key == "dependencies" || key == "references" || key == "assignee" {
				activeList = key
			}
			continue
		}
		if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
			inner := strings.TrimSpace(val[1 : len(val)-1])
			if inner != "" {
				for _, part := range strings.Split(inner, ",") {
					appendListField(task, key, unquoteYAML(strings.TrimSpace(part)))
				}
			}
			continue
		}
		setScalarField(task, key, unquoteYAML(val))
	}
}

// setScalarField assigns a single scalar frontmatter key onto task.
func setScalarField(task *Task, key, val string) {
	switch key {
	case "id":
		task.ID = val
	case "title":
		task.Title = val
	case "status":
		task.Status = val
	case "priority":
		task.Priority = strings.ToLower(val)
	case "project":
		task.Project = val
	case "due_date":
		task.DueDate = val
	case "created_date":
		task.CreatedAt = parseTimestamp(val)
	case "updated_date":
		task.UpdatedAt = parseTimestamp(val)
	case "ordinal":
		if n, err := strconv.ParseFloat(val, 64); err == nil {
			task.Ordinal = n
		}
	}
}

// appendListField appends one item to a list field on task.
func appendListField(task *Task, key, val string) {
	if val == "" {
		return
	}
	switch key {
	case "labels":
		task.Labels = append(task.Labels, val)
	case "dependencies":
		task.Dependencies = append(task.Dependencies, val)
	case "references":
		task.References = append(task.References, val)
	}
}

// unquoteYAML strips surrounding single or double quotes from a YAML scalar.
func unquoteYAML(s string) string {
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// parseTimestamp parses ISO-8601 and Backlog.md date strings into UTC time.
func parseTimestamp(s string) time.Time {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

// extractSection returns the body under "## <heading>", stripping section markers.
func extractSection(body, heading string) string {
	marker := "## " + heading
	idx := strings.Index(body, marker)
	if idx < 0 {
		return ""
	}
	rest := body[idx+len(marker):]
	if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[nl+1:]
	}
	if next := strings.Index(rest, "\n## "); next >= 0 {
		rest = rest[:next]
	}

	// Remove Backlog.md HTML comment markers
	lines := strings.Split(rest, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "<!-- SECTION:") && strings.HasSuffix(t, "-->") {
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// latestSummaryLine picks a concise one-line status hint from notes or description.
func latestSummaryLine(notes, desc string) string {
	// Prefer the last non-link, non-empty line in Implementation Notes
	if notes != "" {
		lines := strings.Split(notes, "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			t := strings.TrimSpace(lines[i])
			if t == "" || t == "Links:" || strings.HasPrefix(t, "- http") || strings.Contains(t, ": https://") {
				continue
			}
			return truncateLine(t, 180)
		}
	}
	if desc != "" {
		for _, line := range strings.Split(desc, "\n") {
			t := strings.TrimSpace(line)
			if t != "" {
				return truncateLine(t, 180)
			}
		}
	}
	return ""
}

// truncateLine shortens text to max runes with an ellipsis.
func truncateLine(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen-1]) + "…"
}

// compareTaskID orders TASK-10 before TASK-100, handling dotted subtasks like TASK-104.1.
func compareTaskID(a, b string) int {
	pa := taskIDParts(a)
	pb := taskIDParts(b)
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	if len(pa) != len(pb) {
		if len(pa) < len(pb) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// taskIDParts extracts numeric segments from a task ID such as "TASK-104.1".
func taskIDParts(id string) []int {
	trimmed := strings.TrimPrefix(strings.ToUpper(id), "TASK-")
	segs := strings.Split(trimmed, ".")
	parts := make([]int, 0, len(segs))
	for _, seg := range segs {
		n, err := strconv.Atoi(seg)
		if err != nil {
			return nil
		}
		parts = append(parts, n)
	}
	return parts
}
