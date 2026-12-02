package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServerBoardEndpoint(t *testing.T) {
	dir := t.TempDir()
	tasksDir := filepath.Join(dir, "backlog", "tasks")
	if err := os.MkdirAll(tasksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	sample := `---
id: TASK-10
title: Test deploy gate
status: To Do
created_date: '2026-12-01T10:00:00Z'
---
`
	if err := os.WriteFile(filepath.Join(tasksDir, "task-10.md"), []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(ServerOptions{BoardDir: dir})
	req := httptest.NewRequest(http.MethodGet, "/api/board", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var snap BoardSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("decode board: %v", err)
	}
	if len(snap.Tasks) != 1 || snap.Tasks[0].ID != "TASK-10" {
		t.Fatalf("unexpected board snapshot: %+v", snap)
	}
}
