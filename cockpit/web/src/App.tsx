import { useCallback, useEffect, useMemo, useState } from "react";
import { fetchBoard, refreshBoard, updateTaskStatus } from "./api";
import { ChainsView } from "./components/ChainsView";
import { DetailDrawer } from "./components/DetailDrawer";
import { GraphView } from "./components/GraphView";
import { QueueView } from "./components/QueueView";
import type { BoardSnapshot, Bucket, TaskStatus, TaskView, ViewMode } from "./types";

const BUCKET_TABS: { key: Bucket | "open"; label: string; countKey?: keyof BoardSnapshot["counts"] }[] = [
  { key: "open", label: "OPEN" },
  { key: "unblocked", label: "UNBLOCKED", countKey: "unblocked" },
  { key: "in_progress", label: "IN PROGRESS", countKey: "inProgress" },
  { key: "to_do", label: "TO DO", countKey: "toDo" },
  { key: "blocked", label: "BLOCKED", countKey: "blocked" },
  { key: "waiting", label: "WAITING", countKey: "waiting" },
  { key: "done", label: "DONE", countKey: "done" },
];

const VIEWS = ["queue", "chains", "graph"] as const;

function currentView(): ViewMode {
  const path = window.location.pathname.replace(/\/$/, "");
  return VIEWS.find((mode) => path === `/${mode}`) ?? "queue";
}

export function App() {
  const [board, setBoard] = useState<BoardSnapshot | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [view, setView] = useState(currentView);
  const [bucketFilter, setBucketFilter] = useState<Bucket | "open">("open");
  const [projectFilter, setProjectFilter] = useState<string>("all");
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);

  // Keep filters in memory while navigating between views.
  function navigate(mode: ViewMode) {
    if (window.location.pathname !== `/${mode}`) {
      window.history.pushState(null, "", `/${mode}`);
      setView(mode);
    }
  }

  useEffect(() => {
    const onPopState = () => setView(currentView());
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, []);

  // Poll /api/board every 15 seconds so edits from CLI/agents appear live
  const load = useCallback(async () => {
    try {
      const snap = await fetchBoard();
      setBoard(snap);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }, []);

  useEffect(() => {
    void load();
    const timer = window.setInterval(() => void load(), 15000);
    return () => window.clearInterval(timer);
  }, [load]);

  // Index tasks by ID for fast lookups in Chains, Graph, and DetailDrawer
  const tasksById = useMemo(() => {
    const map = new Map<string, TaskView>();
    if (board) {
      for (const t of board.tasks) {
        map.set(t.id, t);
      }
    }
    return map;
  }, [board]);

  // Apply bucket, project, and text search filters for Queue view
  const filteredTasks = useMemo(() => {
    if (!board) {
      return [];
    }
    const q = query.trim().toLowerCase();
    return board.tasks.filter((t) => {
      if (bucketFilter === "open" && t.bucket === "done") {
        return false;
      }
      if (bucketFilter !== "open" && t.bucket !== bucketFilter) {
        return false;
      }
      if (projectFilter !== "all" && t.project !== projectFilter) {
        return false;
      }
      if (q) {
        const hay = `${t.id} ${t.title} ${t.summary ?? ""} ${t.labels.join(" ")}`.toLowerCase();
        if (!hay.includes(q)) {
          return false;
        }
      }
      return true;
    });
  }, [board, bucketFilter, projectFilter, query]);

  const handleSetStatus = async (opts: { id: string; status: TaskStatus }) => {
    setBusyId(opts.id);
    try {
      const snap = await updateTaskStatus(opts);
      setBoard(snap);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusyId(null);
    }
  };

  const handleRefreshPRs = async () => {
    setRefreshing(true);
    try {
      const snap = await refreshBoard();
      setBoard(snap);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setRefreshing(false);
    }
  };

  const selectedTask = selectedId ? tasksById.get(selectedId) ?? null : null;
  const openCount = board
    ? board.counts.unblocked +
      board.counts.inProgress +
      board.counts.toDo +
      board.counts.blocked +
      board.counts.waiting
    : 0;

  return (
    <div className="app-shell">
      {/* Top header matching PR Shepherd's compact status bar */}
      <header className="top-bar">
        <div className="top-bar-left">
          <h1 className="brand">Backlog Cockpit</h1>
          <span className="live-pill">Live</span>
          {board?.prUpdated && (
            <span className="polled-meta">
              PRs checked {new Date(board.prUpdated).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}
            </span>
          )}
        </div>

        <div className="top-bar-right">
          {/* View mode toggle: Queue | Chains | Graph */}
          <nav className="segmented" aria-label="Cockpit views">
            {VIEWS.map((mode) => (
              <a
                key={mode}
                href={`/${mode}`}
                aria-current={view === mode ? "page" : undefined}
                className={`seg-btn ${view === mode ? "active" : ""}`}
                onClick={(event) => {
                  if (event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey) {
                    event.preventDefault();
                    navigate(mode);
                  }
                }}
              >
                {mode === "queue" ? "Queue" : mode === "chains" ? "Chains" : "Graph"}
              </a>
            ))}
          </nav>

          <button
            type="button"
            className="btn-subtle"
            disabled={refreshing}
            onClick={handleRefreshPRs}
          >
            {refreshing ? "Refreshing…" : "Refresh PRs"}
          </button>
        </div>
      </header>

      {/* Secondary bar: search, project filter, and bucket count tabs */}
      <div className="sub-bar">
        <div className="filters-left">
          <input
            type="search"
            className="search-input"
            placeholder="Filter tasks, IDs, labels…"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
          {board && board.projects.length > 0 && (
            <select
              className="project-select"
              value={projectFilter}
              onChange={(e) => setProjectFilter(e.target.value)}
            >
              <option value="all">All projects</option>
              {board.projects.map((p) => (
                <option key={p} value={p}>
                  {p}
                </option>
              ))}
            </select>
          )}
        </div>

        {board && (
          <nav className="bucket-strip" aria-label="Task buckets">
            {BUCKET_TABS.map((tab) => {
              const count = tab.countKey ? board.counts[tab.countKey] : openCount;
              const active = bucketFilter === tab.key && view === "queue";
              return (
                <button
                  key={tab.key}
                  type="button"
                  className={`bucket-tab tab-${tab.key} ${active ? "active" : ""}`}
                  onClick={() => {
                    setBucketFilter(tab.key);
                    navigate("queue");
                  }}
                >
                  {tab.label} <strong>{count}</strong>
                </button>
              );
            })}
          </nav>
        )}
      </div>

      {error && <div className="error-banner">{error}</div>}

      <main className="main-content">
        {!board ? (
          <div className="empty-state">Loading board…</div>
        ) : view === "queue" ? (
          <QueueView
            tasks={filteredTasks}
            onSelect={(t) => setSelectedId(t.id)}
            onSetStatus={handleSetStatus}
            busyId={busyId}
          />
        ) : view === "chains" ? (
          <ChainsView
            chains={board.chains}
            tasksById={tasksById}
            onSelect={(t) => setSelectedId(t.id)}
          />
        ) : (
          <GraphView
            chains={board.chains}
            tasksById={tasksById}
            onSelect={(t) => setSelectedId(t.id)}
          />
        )}
      </main>

      <DetailDrawer
        task={selectedTask}
        tasksById={tasksById}
        onClose={() => setSelectedId(null)}
        onSelect={(t) => setSelectedId(t.id)}
        onSetStatus={handleSetStatus}
        busyId={busyId}
      />
    </div>
  );
}
