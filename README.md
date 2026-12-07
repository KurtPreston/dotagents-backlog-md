# dotagents-backlog-md

A [dotagents](https://github.com/KurtPreston/dotagents) plugin for tracking all work in one [Backlog.md](https://github.com/MrLesk/Backlog.md) board at `~/Code/tasks`, with agent rules, skills, background sync, and a local DAG Cockpit UI.

## Setup

```sh
brew install backlog-md
npm install -g @github/copilot   # then run `copilot login` once
cd ~/Code/dotagents && ./install.sh
~/.agents/bin/backlog-md-schedule install
```

Initialize `~/Code/tasks` with `backlog init` and columns `To Do`, `In Progress`, `Waiting`, `Done` (default `To Do`). Export `BACKLOG_CWD=~/Code/tasks` in `~/.localrc` so interactive `backlog` commands target it from any directory (use `BACKLOG_CWD=.` for a repo-local board). Machine-specific settings live in git-ignored `config.jsonc` (copy from `config.example.jsonc`).

## Usage

```sh
backlog task list --plain   # text list by column
backlog board               # terminal Kanban board
```

- **Web board:** http://localhost:6420/board (managed by `backlog-md-schedule`).
- **DAG Cockpit:** http://127.0.0.1:6421 — high-density Queue, Chains, and SVG Graph UI (configure under `cockpit` in `config.jsonc`; rebuild with `~/.agents/bin/backlog-md-cockpit --rebuild`).

## Skills

- `/task <id or query>` — pick up a task and act on its column (plan To Do, resume In Progress, unblock Waiting, verify Done).
- `/backlog-triage` — archive prior weeks' Done tasks, surface failed/running/queued agent work and unread `report` tasks, and triage Waiting/To Do items.
- `/sidequest [--now | --queue | --handoff]` — write an agent brief into a task and hand off, launch, or queue it.
- `/campaign` — break multi-PR work into a dependency graph of tasks with test checkpoints and run it in waves.
- `/weekly-review` — generate a weekly retrospective from the board, git history, agent sessions, and PRs.

## Operations

See [docs/operations.md](docs/operations.md) for `launchd` scheduling, multi-machine git sync and conflict resolution, agent delegation modes, and serving the web board from a fork.


