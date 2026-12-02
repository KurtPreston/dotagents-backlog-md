import { useState } from "react";
import { copyTaskPrompt, formatAge, shortPRLabel } from "../api";
import type { Bucket, TaskStatus, TaskView } from "../types";

interface QueueViewProps {
  tasks: TaskView[];
  onSelect: (task: TaskView) => void;
  onSetStatus: (opts: { id: string; status: TaskStatus }) => void;
  busyId: string | null;
}

const BUCKET_LABELS: Record<Bucket, string> = {
  unblocked: "Unblocked",
  in_progress: "In Progress",
  to_do: "To Do",
  blocked: "Blocked",
  waiting: "Waiting",
  done: "Done",
};

const STAGES: { key: TaskStatus; label: string }[] = [
  { key: "To Do", label: "To Do" },
  { key: "In Progress", label: "In Progress" },
  { key: "Waiting", label: "Waiting" },
  { key: "Done", label: "Done" },
];

export function QueueView({ tasks, onSelect, onSetStatus, busyId }: QueueViewProps) {
  const [copiedId, setCopiedId] = useState<string | null>(null);

  // Copy `/task TASK-N` to the clipboard with brief button confirmation
  const handleCopy = async (e: React.MouseEvent, id: string) => {
    e.stopPropagation();
    await copyTaskPrompt(id);
    setCopiedId(id);
    window.setTimeout(() => {
      setCopiedId((cur) => (cur === id ? null : cur));
    }, 1500);
  };

  if (tasks.length === 0) {
    return <div className="empty-state">No tasks match the current filters.</div>;
  }

  return (
    <div className="queue-list">
      {tasks.map((task) => {
        const isBusy = busyId === task.id;
        return (
          <div
            key={task.id}
            className={`task-row bucket-${task.bucket}`}
            onClick={() => onSelect(task)}
          >
            {/* Left column: title, summary/reason, and metadata badges */}
            <div className="row-main">
              <div className="row-title-line">
                <span className="task-id">{task.id}</span>
                <span className="task-title">{task.title}</span>
                {task.priority === "high" && <span className="pill pill-high">high</span>}
                {task.dueDate && <span className="pill pill-due">due {task.dueDate}</span>}
              </div>

              {(task.unblockReason || task.summary) && (
                <div className="row-summary">
                  {task.unblockReason && (
                    <span className="unblock-banner">{task.unblockReason} → </span>
                  )}
                  <span>{task.summary || "Ready to pick up"}</span>
                </div>
              )}

              {/* Meta chips: bucket, project, age, PRs, blockers, dependents */}
              <div className="row-meta">
                <span className={`pill pill-bucket-${task.bucket}`}>
                  {BUCKET_LABELS[task.bucket]}
                </span>
                {task.project && <span className="meta-text">{task.project}</span>}
                <span className={`meta-age ${task.isStale ? "stale" : ""}`}>
                  {formatAge(task.ageHours)}
                </span>

                {task.pullRequests.map((pr) => (
                  <a
                    key={pr.url}
                    href={pr.url}
                    target="_blank"
                    rel="noreferrer"
                    className={`pill pill-pr-${pr.state.toLowerCase()}`}
                    onClick={(e) => e.stopPropagation()}
                  >
                    {shortPRLabel(pr)} · {pr.isDraft ? "draft" : pr.state.toLowerCase()}
                  </a>
                ))}

                {task.blockedBy.map((dep) => (
                  <span
                    key={dep.id}
                    className={`pill ${dep.status === "Done" ? "pill-dep-done" : "pill-dep-open"}`}
                  >
                    ← {dep.id} ({dep.status})
                  </span>
                ))}

                {task.unblocks.length > 0 && (
                  <span className="pill pill-unblocks">
                    → unblocks {task.unblocks.length}
                  </span>
                )}
              </div>
            </div>

            {/* Right column: status stage strip + quick actions */}
            <div className="row-right" onClick={(e) => e.stopPropagation()}>
              <div className="stage-strip">
                {STAGES.map((st) => {
                  const active = task.status === st.key;
                  return (
                    <button
                      key={st.key}
                      type="button"
                      disabled={isBusy}
                      className={`stage-pill ${active ? `active stage-${st.key.toLowerCase().replace(" ", "-")}` : ""}`}
                      onClick={() => onSetStatus({ id: task.id, status: st.key })}
                    >
                      {st.label}
                    </button>
                  );
                })}
              </div>

              <div className="row-actions">
                <button
                  type="button"
                  className="btn-subtle"
                  onClick={(e) => handleCopy(e, task.id)}
                >
                  {copiedId === task.id ? "Copied!" : "Copy /task"}
                </button>
                <button
                  type="button"
                  className="btn-subtle"
                  onClick={() => onSelect(task)}
                >
                  Details ▾
                </button>
              </div>
            </div>
          </div>
        );
      })}
    </div>
  );
}
