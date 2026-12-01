package main

import (
	"testing"
	"time"
)

func TestBuildBoardClassificationAndChains(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	tasks := []Task{
		{
			ID:        "TASK-1",
			Title:     "Weekly deploy",
			Status:    "To Do",
			Priority:  "high",
			UpdatedAt: now.Add(-2 * time.Hour),
		},
		{
			ID:           "TASK-2",
			Title:        "Post-deploy backfill",
			Status:       "Waiting",
			Dependencies: []string{"TASK-1"},
			UpdatedAt:    now.Add(-96 * time.Hour),
		},
		{
			ID:        "TASK-3",
			Title:     "Done prerequisite",
			Status:    "Done",
			UpdatedAt: now.Add(-10 * time.Hour),
		},
		{
			ID:           "TASK-4",
			Title:        "Unblocked by done dep",
			Status:       "Waiting",
			Dependencies: []string{"TASK-3"},
			UpdatedAt:    now.Add(-4 * time.Hour),
		},
		{
			ID:         "TASK-5",
			Title:      "Waiting on merged PR",
			Status:     "Waiting",
			References: []string{"https://github.com/acme/repo/pull/99"},
			UpdatedAt:  now.Add(-5 * time.Hour),
		},
		{
			ID:        "TASK-6",
			Title:     "Unread report",
			Status:    "To Do",
			Labels:    []string{"report"},
			UpdatedAt: now.Add(-1 * time.Hour),
		},
	}

	prs := map[string]PRInfo{
		"https://github.com/acme/repo/pull/99": {
			URL:    "https://github.com/acme/repo/pull/99",
			Repo:   "acme/repo",
			Number: 99,
			State:  "MERGED",
		},
	}

	snap := BuildBoard(tasks, prs, now)
	byID := map[string]TaskView{}
	for _, v := range snap.Tasks {
		byID[v.ID] = v
	}

	// Verify bucket classification
	if byID["TASK-1"].Bucket != "to_do" || len(byID["TASK-1"].Unblocks) != 1 {
		t.Fatalf("expected TASK-1 to_do unblocking 1 task, got %+v", byID["TASK-1"])
	}
	if byID["TASK-2"].Bucket != "blocked" || !byID["TASK-2"].IsStale {
		t.Fatalf("expected TASK-2 blocked and stale, got %+v", byID["TASK-2"])
	}
	if byID["TASK-4"].Bucket != "unblocked" {
		t.Fatalf("expected TASK-4 unblocked (dep Done), got %q", byID["TASK-4"].Bucket)
	}
	if byID["TASK-5"].Bucket != "unblocked" {
		t.Fatalf("expected TASK-5 unblocked (PR merged), got %q", byID["TASK-5"].Bucket)
	}
	if byID["TASK-6"].Bucket != "unblocked" || !byID["TASK-6"].IsReport {
		t.Fatalf("expected TASK-6 unblocked report, got %+v", byID["TASK-6"])
	}
	if snap.Counts.Unblocked != 3 {
		t.Fatalf("expected 3 unblocked tasks, got %d", snap.Counts.Unblocked)
	}

	// Verify 2 dependency chains (TASK-1->TASK-2 and TASK-3->TASK-4)
	if len(snap.Chains) != 2 {
		t.Fatalf("expected 2 chains, got %d", len(snap.Chains))
	}
}
