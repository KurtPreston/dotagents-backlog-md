import type { BoardSnapshot, PRInfo, TaskStatus } from "./types";

// Fetch the latest board snapshot from the local Go backend.
export async function fetchBoard(): Promise<BoardSnapshot> {
  const resp = await fetch("/api/board");
  if (!resp.ok) {
    throw new Error(`Board request failed (${resp.status})`);
  }
  return (await resp.json()) as BoardSnapshot;
}

// Trigger an immediate GitHub/PR-Shepherd refresh and return the updated snapshot.
export async function refreshBoard(): Promise<BoardSnapshot> {
  const resp = await fetch("/api/refresh", { method: "POST" });
  if (!resp.ok) {
    throw new Error(`Refresh failed (${resp.status})`);
  }
  return (await resp.json()) as BoardSnapshot;
}

// Update a task's status through the backend (which invokes the backlog CLI).
export async function updateTaskStatus(opts: {
  id: string;
  status: TaskStatus;
  summary?: string;
}): Promise<BoardSnapshot> {
  const resp = await fetch(`/api/tasks/${encodeURIComponent(opts.id)}/status`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ status: opts.status, summary: opts.summary }),
  });
  if (!resp.ok) {
    const errBody = (await resp.json().catch(() => ({}))) as { error?: string };
    throw new Error(errBody.error || `Status update failed (${resp.status})`);
  }
  return (await resp.json()) as BoardSnapshot;
}

// Format elapsed hours into a compact age string like "20m", "4h", or "3d".
export function formatAge(hours: number): string {
  if (hours < 1) {
    const mins = Math.max(1, Math.round(hours * 60));
    return `${mins}m ago`;
  }
  if (hours < 24) {
    return `${Math.round(hours)}h ago`;
  }
  const days = Math.round(hours / 24);
  return `${days}d ago`;
}

// Render a short repo#num label for a GitHub PR pill.
export function shortPRLabel(pr: PRInfo): string {
  const repoName = pr.repo.split("/")[1] || pr.repo;
  return `${repoName}#${pr.number}`;
}

// Copy a /task prompt for spinning up a focused Zed or CLI agent session.
export async function copyTaskPrompt(taskId: string): Promise<void> {
  await navigator.clipboard.writeText(`/task ${taskId}`);
}
