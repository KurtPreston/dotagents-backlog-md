import { useMemo, useState } from "react";
import type { Chain, TaskView } from "../types";

interface GraphViewProps {
  chains: Chain[];
  tasksById: Map<string, TaskView>;
  onSelect: (task: TaskView) => void;
}

interface NodePos {
  id: string;
  x: number;
  y: number;
}

interface LayoutEdge {
  from: string;
  to: string;
  x1: number;
  y1: number;
  x2: number;
  y2: number;
}

const NODE_W = 240;
const NODE_H = 74;
const COL_GAP = 84;
const ROW_GAP = 22;
const COMP_GAP = 46;
const PAD = 24;

export function GraphView({ chains, tasksById, onSelect }: GraphViewProps) {
  const [hoveredId, setHoveredId] = useState<string | null>(null);

  // Compute deterministic layered (x, y) coordinates for every chain
  const layout = useMemo(() => {
    const nodes: NodePos[] = [];
    const posById = new Map<string, NodePos>();
    const edges: LayoutEdge[] = [];
    let cursorY = PAD;
    let maxX = 640;

    for (const chain of chains) {
      let maxRows = 1;
      for (const st of chain.stages) {
        if (st.tasks.length > maxRows) {
          maxRows = st.tasks.length;
        }
      }
      const compHeight = maxRows * NODE_H + (maxRows - 1) * ROW_GAP;

      for (const st of chain.stages) {
        const x = PAD + st.stage * (NODE_W + COL_GAP);
        const colHeight = st.tasks.length * NODE_H + (st.tasks.length - 1) * ROW_GAP;
        const startY = cursorY + (compHeight - colHeight) / 2;

        st.tasks.forEach((id, rowIdx) => {
          const pos = { id, x, y: startY + rowIdx * (NODE_H + ROW_GAP) };
          nodes.push(pos);
          posById.set(id, pos);
          if (x + NODE_W + PAD > maxX) {
            maxX = x + NODE_W + PAD;
          }
        });
      }

      for (const edge of chain.edges) {
        const a = posById.get(edge.from);
        const b = posById.get(edge.to);
        if (a && b) {
          edges.push({
            from: edge.from,
            to: edge.to,
            x1: a.x + NODE_W,
            y1: a.y + NODE_H / 2,
            x2: b.x,
            y2: b.y + NODE_H / 2,
          });
        }
      }
      cursorY += compHeight + COMP_GAP;
    }

    return { nodes, edges, width: maxX, height: Math.max(260, cursorY) };
  }, [chains]);

  // Compute upstream + downstream connected set for hover highlighting
  const highlighted = useMemo(() => {
    if (!hoveredId) {
      return null;
    }
    const set = new Set<string>([hoveredId]);
    const walk = (dir: "up" | "down") => {
      const queue = [hoveredId];
      while (queue.length > 0) {
        const cur = queue.shift()!;
        for (const e of layout.edges) {
          const next = dir === "up" ? (e.to === cur ? e.from : null) : e.from === cur ? e.to : null;
          if (next && !set.has(next)) {
            set.add(next);
            queue.push(next);
          }
        }
      }
    };
    walk("up");
    walk("down");
    return set;
  }, [hoveredId, layout.edges]);

  if (chains.length === 0) {
    return (
      <div className="empty-state">
        No dependency graph to draw yet. Link tasks with <code>--dep TASK-ID</code>.
      </div>
    );
  }

  return (
    <div className="graph-canvas-wrap">
      <div className="graph-hint">
        Hover any node to highlight its upstream blockers and downstream ripple. Click to inspect.
      </div>
      <svg
        className="graph-svg"
        width={layout.width}
        height={layout.height}
        viewBox={`0 0 ${layout.width} ${layout.height}`}
      >
        <defs>
          <marker
            id="arrow"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="6"
            markerHeight="6"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#94a3b8" />
          </marker>
          <marker
            id="arrow-active"
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="6"
            markerHeight="6"
            orient="auto-start-reverse"
          >
            <path d="M 0 1 L 10 5 L 0 9 z" fill="#2563eb" />
          </marker>
        </defs>

        {/* Directed Bezier dependency edges */}
        {layout.edges.map((e) => {
          const midX = (e.x1 + e.x2) / 2;
          const active = highlighted ? highlighted.has(e.from) && highlighted.has(e.to) : false;
          const dimmed = highlighted ? !active : false;
          return (
            <path
              key={`${e.from}->${e.to}`}
              d={`M ${e.x1} ${e.y1} C ${midX} ${e.y1}, ${midX} ${e.y2}, ${e.x2} ${e.y2}`}
              className={`graph-edge ${active ? "active" : ""} ${dimmed ? "dimmed" : ""}`}
              markerEnd={active ? "url(#arrow-active)" : "url(#arrow)"}
            />
          );
        })}

        {/* Task nodes */}
        {layout.nodes.map((node) => {
          const task = tasksById.get(node.id);
          if (!task) {
            return null;
          }
          const active = highlighted ? highlighted.has(node.id) : false;
          const dimmed = highlighted ? !active : false;
          return (
            <g
              key={node.id}
              transform={`translate(${node.x}, ${node.y})`}
              className={`graph-node bucket-${task.bucket} ${active ? "active" : ""} ${dimmed ? "dimmed" : ""}`}
              onMouseEnter={() => setHoveredId(node.id)}
              onMouseLeave={() => setHoveredId(null)}
              onClick={() => onSelect(task)}
            >
              <rect width={NODE_W} height={NODE_H} rx="8" className="graph-node-rect" />
              <foreignObject width={NODE_W} height={NODE_H}>
                <div className="graph-node-body">
                  <div className="graph-node-top">
                    <span className={`dot dot-${task.bucket}`} />
                    <span className="task-id">{task.id}</span>
                    <span className="graph-node-status">
                      {task.unblockReason ? "Unblocked" : task.status}
                    </span>
                  </div>
                  <div className="graph-node-title">{task.title}</div>
                </div>
              </foreignObject>
            </g>
          );
        })}
      </svg>
    </div>
  );
}
