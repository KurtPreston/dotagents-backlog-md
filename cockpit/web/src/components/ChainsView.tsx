import { formatAge, shortPRLabel } from "../api";
import type { Chain, TaskView } from "../types";

interface ChainsViewProps {
  chains: Chain[];
  tasksById: Map<string, TaskView>;
  onSelect: (task: TaskView) => void;
}

export function ChainsView({ chains, tasksById, onSelect }: ChainsViewProps) {
  if (chains.length === 0) {
    return (
      <div className="empty-state">
        No dependency chains yet. Link tasks with <code>--dep TASK-ID</code> to see chains here.
      </div>
    );
  }

  return (
    <div className="chains-grid">
      {chains.map((chain) => {
        // Count total tasks and completed tasks in this chain
        const allIds = chain.stages.flatMap((s) => s.tasks);
        const doneCount = allIds.filter((id) => tasksById.get(id)?.status === "Done").length;

        return (
          <section key={chain.id} className="chain-card">
            <header className="chain-header">
              <div>
                <span className="task-id">{chain.id}</span>
                <span className="chain-title">{chain.title}</span>
              </div>
              <span className="chain-progress">
                {doneCount}/{allIds.length} done · {chain.edges.length} links
              </span>
            </header>

            <div className="chain-stages">
              {chain.stages.map((stage, idx) => (
                <div key={stage.stage} className="chain-stage-wrap">
                  {idx > 0 && <div className="chain-arrow" aria-hidden="true">→</div>}
                  <div className="chain-stage">
                    <div className="stage-heading">Stage {stage.stage + 1}</div>
                    <div className="stage-nodes">
                      {stage.tasks.map((id) => {
                        const task = tasksById.get(id);
                        if (!task) {
                          return null;
                        }
                        return (
                          <button
                            key={id}
                            type="button"
                            className={`chain-node bucket-${task.bucket}`}
                            onClick={() => onSelect(task)}
                          >
                            <div className="chain-node-top">
                              <span className={`dot dot-${task.bucket}`} />
                              <span className="task-id">{task.id}</span>
                              <span className={`meta-age ${task.isStale ? "stale" : ""}`}>
                                {formatAge(task.ageHours)}
                              </span>
                            </div>
                            <div className="chain-node-title">{task.title}</div>
                            <div className="chain-node-meta">
                              <span className={`pill pill-bucket-${task.bucket}`}>
                                {task.unblockReason ? "Unblocked" : task.status}
                              </span>
                              {task.pullRequests.slice(0, 1).map((pr) => (
                                <span
                                  key={pr.url}
                                  className={`pill pill-pr-${pr.state.toLowerCase()}`}
                                >
                                  {shortPRLabel(pr)} · {pr.state.toLowerCase()}
                                </span>
                              ))}
                            </div>
                          </button>
                        );
                      })}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </section>
        );
      })}
    </div>
  );
}
