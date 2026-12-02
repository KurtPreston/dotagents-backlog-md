export type Bucket =
  | "unblocked"
  | "in_progress"
  | "to_do"
  | "blocked"
  | "waiting"
  | "done";

export type TaskStatus = "To Do" | "In Progress" | "Waiting" | "Done";

export interface PRInfo {
  url: string;
  repo: string;
  number: number;
  title?: string;
  state: string;
  isDraft?: boolean;
  checks?: string;
  shepherd?: string;
  updatedAt?: string;
}

export interface EdgeRef {
  id: string;
  title: string;
  status: string;
}

export interface TaskView {
  id: string;
  title: string;
  status: TaskStatus;
  priority?: string;
  project?: string;
  dueDate?: string;
  createdAt: string;
  updatedAt: string;
  labels: string[];
  dependencies: string[];
  references: string[];
  description?: string;
  notes?: string;
  summary?: string;
  bucket: Bucket;
  unblockReason?: string;
  ageHours: number;
  isStale: boolean;
  isReport: boolean;
  blockedBy: EdgeRef[];
  unblocks: EdgeRef[];
  pullRequests: PRInfo[];
  hasOpenBlockers: boolean;
}

export interface ChainStage {
  stage: number;
  tasks: string[];
}

export interface ChainEdge {
  from: string;
  to: string;
}

export interface Chain {
  id: string;
  title: string;
  stages: ChainStage[];
  edges: ChainEdge[];
}

export interface Counts {
  unblocked: number;
  inProgress: number;
  toDo: number;
  blocked: number;
  waiting: number;
  done: number;
}

export interface BoardSnapshot {
  now: string;
  boardDir: string;
  counts: Counts;
  tasks: TaskView[];
  chains: Chain[];
  prUpdated?: string;
  projects: string[];
}

export type ViewMode = "queue" | "chains" | "graph";
