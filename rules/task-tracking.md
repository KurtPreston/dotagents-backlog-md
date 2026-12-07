## Task Tracking

I track all work in one private [Backlog.md](https://github.com/MrLesk/Backlog.md) board at `~/Code/tasks`.

### Availability & CLI

Check once per session before running `backlog` or `backlog-md-sync`:

```sh
[ "${BACKLOG_DISABLE:-0}" != "1" ] && [ ! -e ~/.no-backlog ] && command -v backlog >/dev/null && [ -d ~/Code/tasks ]
```

If that fails, skip Backlog.md silently (or report it's unavailable if a backlog skill was explicitly invoked). Otherwise always pass `BACKLOG_CWD=~/Code/tasks` and `--plain`:

- Change tasks only via `backlog` commands (never hand-edit task files or hand-run `git commit` in `~/Code/tasks`). If a sandbox blocks writes to `~/Code/tasks`, ask for access.
- Keep titles short (~6 words max; they become filenames and commit messages).
- **Sync:** Run `BACKLOG_CWD=~/Code/tasks ~/.agents/bin/backlog-md-sync --pull` before reading or creating tasks, and `BACKLOG_CWD=~/Code/tasks ~/.agents/bin/backlog-md-sync` after a batch of edits. Unreachable remotes are non-fatal; on an unmerged conflict, stop and tell me.
- **Keep private:** Never mention Backlog.md task IDs (`TASK-147`) or titles in PRs, commits, branch names, code comments, issues, or messages others read. Describe the work and link shared trackers (GitHub/Linear) instead.

### Workflow & Columns

Track any session that creates a branch or commit (read-only questions/reviews don't need a task). Offer to add non-code to-dos I mention (with `--due-date YYYY-MM-DD` if dated).

- **Columns (decided by whose move it is):** `To Do` (my move, not active), `In Progress` (active now), `Waiting` (blocked on someone/something else, e.g. PR in review or dependency), `Done` (finished).
- **Start:** Reuse a matching open task or create one in `In Progress` labeled with the repo name (plus `--project` if a rule names one).
- **During:** Append notes for key decisions/state; record deferred work or follow-ups as new `To Do` tasks.
- **Finish:** Move to `Done` with `--final-summary`, or to `Waiting` with the PR/blocker linked and noted, or leave `In Progress` with where you stopped.
- **Reports (research/audits):** Never mark unread reports `Done` or `Waiting` (weekly archive sweeps `Done`). Write findings starting with a one-line headline into notes or a linked board doc, leave in `To Do`, clear assignee, remove the agent queue label, and add `-l report`.
- **Links:** Pass bare full URLs via repeatable `--ref` / `--add-ref` (never comma-joined), and append a `Links:` block (`- Title: URL`) in notes so titles stay readable.
- **Dependencies:** Model ordering with repeatable `--dep TASK-ID`. Proactively propose `Waiting` follow-ups for post-merge/post-deploy work, use gate tasks for shared milestones, and surface unblocked `Waiting` tasks before closing a blocker as `Done`.
- **Delegation:** When asked to delegate/hand off/assign work to an agent, use the `sidequest` skill.

