package main

import (
	"testing"
)

func TestParseTaskMarkdown(t *testing.T) {
	raw := `---
id: TASK-59
title: Add RackHub incident history
status: In Progress
priority: high
project: YOLO
created_date: '2026-10-28T22:31:00Z'
updated_date: '2026-12-01T21:29:00Z'
due_date: '2026-12-04'
labels:
  - rackhub
  - yolo
dependencies:
  - TASK-348
references:
  - 'https://github.com/acme/app/pull/123'
  - >-
    https://example.com/very/long/url?a=1&b=2
ordinal: 120000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Show incident history in RackHub.
<!-- SECTION:DESCRIPTION:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Initial investigation done.

2026-12-01: Waiting on deploy before backfill.

Links:
- PR: https://github.com/acme/app/pull/123
<!-- SECTION:NOTES:END -->
`
	task, err := ParseTaskMarkdown(raw, "task-59.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID != "TASK-59" || task.Status != "In Progress" || task.Priority != "high" {
		t.Fatalf("unexpected header fields: %+v", task)
	}
	if len(task.Dependencies) != 1 || task.Dependencies[0] != "TASK-348" {
		t.Fatalf("unexpected dependencies: %+v", task.Dependencies)
	}
	if len(task.References) != 2 || task.References[1] != "https://example.com/very/long/url?a=1&b=2" {
		t.Fatalf("unexpected references (folded YAML failed): %+v", task.References)
	}
	if task.Summary != "2026-12-01: Waiting on deploy before backfill." {
		t.Fatalf("unexpected summary: %q", task.Summary)
	}
}
