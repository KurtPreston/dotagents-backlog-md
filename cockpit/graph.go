package main

import (
	"slices"
	"strings"
	"time"
)

// PRInfo is the enriched status of a GitHub pull request referenced by a task.
type PRInfo struct {
	URL       string `json:"url"`
	Repo      string `json:"repo"`
	Number    int    `json:"number"`
	Title     string `json:"title,omitempty"`
	State     string `json:"state"`
	IsDraft   bool   `json:"isDraft,omitempty"`
	Checks    string `json:"checks,omitempty"`
	Shepherd  string `json:"shepherd,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

// TaskView is one task enriched with dependency relationships, age, and PR status.
type TaskView struct {
	Task
	Bucket          string    `json:"bucket"`
	UnblockReason   string    `json:"unblockReason,omitempty"`
	AgeHours        float64   `json:"ageHours"`
	IsStale         bool      `json:"isStale"`
	IsReport        bool      `json:"isReport"`
	BlockedBy       []EdgeRef `json:"blockedBy"`
	Unblocks        []EdgeRef `json:"unblocks"`
	PullRequests    []PRInfo  `json:"pullRequests"`
	HasOpenBlockers bool      `json:"hasOpenBlockers"`
}

// EdgeRef is a compact pointer to an upstream or downstream task.
type EdgeRef struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// ChainStage is one topological rank inside a connected dependency chain.
type ChainStage struct {
	Stage int      `json:"stage"`
	Tasks []string `json:"tasks"`
}

// ChainEdge is a directed dependency edge (From must finish before To).
type ChainEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Chain is one connected component of dependency-linked tasks.
type Chain struct {
	ID     string       `json:"id"`
	Title  string       `json:"title"`
	Stages []ChainStage `json:"stages"`
	Edges  []ChainEdge  `json:"edges"`
}

// Counts summarizes how many tasks sit in each actionable bucket.
type Counts struct {
	Unblocked  int `json:"unblocked"`
	InProgress int `json:"inProgress"`
	ToDo       int `json:"toDo"`
	Blocked    int `json:"blocked"`
	Waiting    int `json:"waiting"`
	Done       int `json:"done"`
}

// BoardSnapshot is the full JSON payload served by /api/board.
type BoardSnapshot struct {
	Now       time.Time   `json:"now"`
	BoardDir  string      `json:"boardDir"`
	Counts    Counts      `json:"counts"`
	Tasks     []TaskView  `json:"tasks"`
	Chains    []Chain     `json:"chains"`
	PRUpdated *time.Time  `json:"prUpdated,omitempty"`
	Projects  []string    `json:"projects"`
}

// BuildBoard computes buckets, reverse dependencies, unblocked hints, and DAG chains.
func BuildBoard(tasks []Task, prs map[string]PRInfo, now time.Time) BoardSnapshot {
	byID := make(map[string]Task, len(tasks))
	reverse := make(map[string][]string, len(tasks))
	projectSet := map[string]bool{}

	// Index tasks and build reverse dependency adjacency list
	for _, t := range tasks {
		byID[t.ID] = t
		if t.Project != "" {
			projectSet[t.Project] = true
		}
		for _, depID := range t.Dependencies {
			reverse[depID] = append(reverse[depID], t.ID)
		}
	}

	// Enrich every task with blockers, dependents, PRs, age, and bucket
	views := make([]TaskView, 0, len(tasks))
	var counts Counts
	ctx := viewContext{byID: byID, reverse: reverse, prs: prs, now: now}
	for _, t := range tasks {
		view := buildTaskView(t, ctx)
		views = append(views, view)
		incrementCount(&counts, view.Bucket)
	}

	// Sort queue by bucket urgency, priority, then staleness
	slices.SortFunc(views, compareTaskViews)

	// Collect sorted unique project names for filter pills
	projects := make([]string, 0, len(projectSet))
	for p := range projectSet {
		projects = append(projects, p)
	}
	slices.Sort(projects)

	return BoardSnapshot{
		Now:      now,
		Counts:   counts,
		Tasks:    views,
		Chains:   buildChains(views),
		Projects: projects,
	}
}

type viewContext struct {
	byID    map[string]Task
	reverse map[string][]string
	prs     map[string]PRInfo
	now     time.Time
}

// buildTaskView computes derived metadata for one task.
func buildTaskView(t Task, ctx viewContext) TaskView {
	// Resolve upstream dependencies and check whether any are still open
	blockedBy := make([]EdgeRef, 0, len(t.Dependencies))
	hasOpenBlockers := false
	allDepsDone := len(t.Dependencies) > 0
	for _, depID := range t.Dependencies {
		dep, ok := ctx.byID[depID]
		if !ok {
			// Missing dependency (e.g. archived Done task) counts as completed
			blockedBy = append(blockedBy, EdgeRef{ID: depID, Title: "(archived)", Status: "Done"})
			continue
		}
		blockedBy = append(blockedBy, EdgeRef{ID: dep.ID, Title: dep.Title, Status: dep.Status})
		if dep.Status != "Done" {
			hasOpenBlockers = true
			allDepsDone = false
		}
	}

	// Resolve downstream dependents that this task unblocks
	downIDs := ctx.reverse[t.ID]
	unblocks := make([]EdgeRef, 0, len(downIDs))
	for _, id := range downIDs {
		if child, ok := ctx.byID[id]; ok {
			unblocks = append(unblocks, EdgeRef{ID: child.ID, Title: child.Title, Status: child.Status})
		}
	}

	// Attach enriched PR status for any GitHub pull request reference
	linkedPRs := make([]PRInfo, 0)
	mergedPRCount := 0
	openPRCount := 0
	for _, ref := range t.References {
		if info, ok := ctx.prs[ref]; ok {
			linkedPRs = append(linkedPRs, info)
			if strings.EqualFold(info.State, "MERGED") {
				mergedPRCount++
			} else if strings.EqualFold(info.State, "OPEN") {
				openPRCount++
			}
		}
	}

	// Compute age since last update and staleness threshold (3 days)
	ageHours := 0.0
	if !t.UpdatedAt.IsZero() && ctx.now.After(t.UpdatedAt) {
		ageHours = ctx.now.Sub(t.UpdatedAt).Hours()
	}
	isReport := slices.Contains(t.Labels, "report")
	isStale := t.Status != "Done" && ageHours >= 72

	// Classify into the cockpit's actionable bucket
	bucket, reason := classifyBucket(classifyInput{
		Status:          t.Status,
		IsReport:        isReport,
		HasOpenBlockers: hasOpenBlockers,
		AllDepsDone:     allDepsDone,
		MergedPRCount:   mergedPRCount,
		OpenPRCount:     openPRCount,
	})

	return TaskView{
		Task:            t,
		Bucket:          bucket,
		UnblockReason:   reason,
		AgeHours:        ageHours,
		IsStale:         isStale,
		IsReport:        isReport,
		BlockedBy:       blockedBy,
		Unblocks:        unblocks,
		PullRequests:    linkedPRs,
		HasOpenBlockers: hasOpenBlockers,
	}
}

type classifyInput struct {
	Status          string
	IsReport        bool
	HasOpenBlockers bool
	AllDepsDone     bool
	MergedPRCount   int
	OpenPRCount     int
}

// classifyBucket maps a task's status, dependencies, and PR states into one cockpit bucket.
func classifyBucket(in classifyInput) (string, string) {
	switch in.Status {
	case "Done":
		return "done", ""
	case "In Progress":
		if in.HasOpenBlockers {
			return "blocked", ""
		}
		return "in_progress", ""
	case "Waiting":
		if in.HasOpenBlockers {
			return "blocked", ""
		}
		if in.AllDepsDone {
			return "unblocked", "All dependencies are Done"
		}
		if in.MergedPRCount > 0 && in.OpenPRCount == 0 {
			return "unblocked", "Linked PR merged"
		}
		return "waiting", ""
	default:
		if in.HasOpenBlockers {
			return "blocked", ""
		}
		if in.IsReport {
			return "unblocked", "Unread report"
		}
		return "to_do", ""
	}
}

// incrementCount tallies a task into the board summary counts.
func incrementCount(c *Counts, bucket string) {
	switch bucket {
	case "unblocked":
		c.Unblocked++
	case "in_progress":
		c.InProgress++
	case "to_do":
		c.ToDo++
	case "blocked":
		c.Blocked++
	case "waiting":
		c.Waiting++
	case "done":
		c.Done++
	}
}

// compareTaskViews orders tasks by bucket priority, task priority, dependents, and age.
func compareTaskViews(a, b TaskView) int {
	ba, bb := bucketOrder(a.Bucket), bucketOrder(b.Bucket)
	if ba != bb {
		return ba - bb
	}
	pa, pb := priorityOrder(a.Priority), priorityOrder(b.Priority)
	if pa != pb {
		return pa - pb
	}
	if len(a.Unblocks) != len(b.Unblocks) {
		return len(b.Unblocks) - len(a.Unblocks)
	}
	return compareTaskID(a.ID, b.ID)
}

func bucketOrder(bucket string) int {
	switch bucket {
	case "unblocked":
		return 0
	case "in_progress":
		return 1
	case "to_do":
		return 2
	case "blocked":
		return 3
	case "waiting":
		return 4
	default:
		return 5
	}
}

func priorityOrder(p string) int {
	switch strings.ToLower(p) {
	case "high":
		return 0
	case "medium":
		return 1
	case "low":
		return 2
	default:
		return 3
	}
}

// buildChains finds every connected component of 2+ tasks linked by dependencies and
// assigns each node a topological stage (0 = root blockers, 1 = next wave, etc.).
func buildChains(views []TaskView) []Chain {
	byID := make(map[string]TaskView, len(views))
	undirected := make(map[string][]string)
	inEdges := make(map[string][]string)

	// Build undirected graph for components and directed graph for stages
	for _, v := range views {
		byID[v.ID] = v
	}
	for _, v := range views {
		for _, dep := range v.Dependencies {
			if _, ok := byID[dep]; !ok {
				continue
			}
			undirected[v.ID] = append(undirected[v.ID], dep)
			undirected[dep] = append(undirected[dep], v.ID)
			inEdges[v.ID] = append(inEdges[v.ID], dep)
		}
	}

	// Collect connected components with at least one edge
	visited := map[string]bool{}
	var chains []Chain
	for _, v := range views {
		if visited[v.ID] || len(undirected[v.ID]) == 0 {
			continue
		}
		comp := bfsComponent(v.ID, undirected, visited)
		chains = append(chains, buildSingleChain(comp, byID, inEdges))
	}

	// Put largest / most-active chains first
	slices.SortFunc(chains, func(a, b Chain) int {
		if len(a.Edges) != len(b.Edges) {
			return len(b.Edges) - len(a.Edges)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return chains
}

// bfsComponent traverses one undirected connected component.
func bfsComponent(start string, adj map[string][]string, visited map[string]bool) []string {
	queue := []string{start}
	visited[start] = true
	var comp []string
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		comp = append(comp, cur)
		for _, next := range adj[cur] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	slices.SortFunc(comp, compareTaskID)
	return comp
}

// buildSingleChain computes longest-path topological stages and edges for one component.
func buildSingleChain(comp []string, byID map[string]TaskView, inEdges map[string][]string) Chain {
	stage := make(map[string]int, len(comp))
	var computeStage func(id string, visiting map[string]bool) int
	computeStage = func(id string, visiting map[string]bool) int {
		if s, ok := stage[id]; ok {
			return s
		}
		if visiting[id] {
			return 0
		}
		visiting[id] = true
		best := 0
		for _, dep := range inEdges[id] {
			d := computeStage(dep, visiting) + 1
			if d > best {
				best = d
			}
		}
		delete(visiting, id)
		stage[id] = best
		return best
	}

	// Group nodes by stage and collect directed edges
	byStage := map[int][]string{}
	maxStage := 0
	var edges []ChainEdge
	for _, id := range comp {
		s := computeStage(id, map[string]bool{})
		if s > maxStage {
			maxStage = s
		}
		byStage[s] = append(byStage[s], id)
		for _, dep := range inEdges[id] {
			edges = append(edges, ChainEdge{From: dep, To: id})
		}
	}

	stages := make([]ChainStage, 0, maxStage+1)
	for s := 0; s <= maxStage; s++ {
		nodes := byStage[s]
		slices.SortFunc(nodes, compareTaskID)
		stages = append(stages, ChainStage{Stage: s, Tasks: nodes})
	}

	// Name the chain after its highest-degree hub node (e.g. a deploy gate)
	hubID := comp[0]
	bestDegree := -1
	for _, id := range comp {
		deg := len(byID[id].Unblocks) + len(inEdges[id])
		if deg > bestDegree {
			bestDegree = deg
			hubID = id
		}
	}
	return Chain{
		ID:     hubID,
		Title:  byID[hubID].Title,
		Stages: stages,
		Edges:  edges,
	}
}
