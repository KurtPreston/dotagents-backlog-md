import { useState } from "react";
import { copyTaskPrompt, formatAge, shortPRLabel } from "../api";
import type { TaskStatus, TaskView } from "../types";

interface DetailDrawerProps {
  task: TaskView | null;
  tasksById: Map<string, TaskView>;
  onClose: () => void;
  onSelect: (task: TaskView) => void;
  onSetStatus: (opts: { id: string; status: TaskStatus }) => void;
  busyId: string | null;
}

const STATUSES: TaskStatus[] = ["To Do", "In Progress", "Waiting", "Done"];

export function DetailDrawer({
  task,
  tasksById,
  onClose,
  onSelect,
  onSetStatus,
  busyId,
}: DetailDrawerProps) {
  const [copied, setCopied] = useState(false);

  if (!task) {
    return null;
  }

  const handleCopy = async () => {
    await copyTaskPrompt(task.id);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };

  return (
    <div className="drawer-backdrop" onClick={onClose}>
      <aside className="drawer" onClick={(e) => e.stopPropagation()}>
        <header className="drawer-header">
          <div>
            <div className="drawer-id-row">
              <span className="task-id">{task.id}</span>
              <span className={`pill pill-bucket-${task.bucket}`}>{task.status}</span>
              <span className={`meta-age ${task.isStale ? "stale" : ""}`}>
                updated {formatAge(task.ageHours)}
              </span>
            </div>
            <h2 className="drawer-title">{task.title}</h2>
          </div>
          <button type="button" className="btn-subtle" onClick={onClose}>
            ✕
          </button>
        </header>

        {/* Status switcher and quick prompt copy */}
        <div className="drawer-actions">
          <div className="stage-strip">
            {STATUSES.map((st) => (
              <button
                key={st}
                type="button"
                disabled={busyId === task.id}
                className={`stage-pill ${task.status === st ? `active stage-${st.toLowerCase().replace(" ", "-")}` : ""}`}
                onClick={() => onSetStatus({ id: task.id, status: st })}
              >
                {st}
              </button>
            ))}
          </div>
          <button type="button" className="btn-primary" onClick={handleCopy}>
            {copied ? "Copied /task!" : `Copy /task ${task.id}`}
          </button>
        </div>

        {/* Upstream blockers & downstream dependents */}
        {(task.blockedBy.length > 0 || task.unblocks.length > 0) && (
          <section className="drawer-section">
            <h3>Dependencies</h3>
            {task.blockedBy.length > 0 && (
              <div className="dep-group">
                <span className="dep-label">Blocked by</span>
                {task.blockedBy.map((dep) => {
                  const target = tasksById.get(dep.id);
                  return (
                    <button
                      key={dep.id}
                      type="button"
                      className="dep-link"
                      disabled={!target}
                      onClick={() => target && onSelect(target)}
                    >
                      <span className="task-id">{dep.id}</span> {dep.title} ({dep.status})
                    </button>
                  );
                })}
              </div>
            )}
            {task.unblocks.length > 0 && (
              <div className="dep-group">
                <span className="dep-label">Unblocks</span>
                {task.unblocks.map((child) => {
                  const target = tasksById.get(child.id);
                  return (
                    <button
                      key={child.id}
                      type="button"
                      className="dep-link"
                      disabled={!target}
                      onClick={() => target && onSelect(target)}
                    >
                      <span className="task-id">{child.id}</span> {child.title} ({child.status})
                    </button>
                  );
                })}
              </div>
            )}
          </section>
        )}

        {/* Linked PRs and external references */}
        {task.references.length > 0 && (
          <section className="drawer-section">
            <h3>References</h3>
            <ul className="ref-list">
              {task.references.map((ref) => {
                const pr = task.pullRequests.find((p) => p.url === ref);
                return (
                  <li key={ref}>
                    <a href={ref} target="_blank" rel="noreferrer">
                      {pr ? `${shortPRLabel(pr)} (${pr.state.toLowerCase()}) — ${pr.title || ref}` : ref}
                    </a>
                  </li>
                );
              })}
            </ul>
          </section>
        )}

        {task.description && (
          <section className="drawer-section">
            <h3>Description</h3>
            <pre className="drawer-text">{task.description}</pre>
          </section>
        )}

        {task.notes && (
          <section className="drawer-section">
            <h3>Implementation Notes</h3>
            <pre className="drawer-text">{task.notes}</pre>
          </section>
        )}
      </aside>
    </div>
  );
}
