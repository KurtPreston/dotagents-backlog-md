# Operations

Setup and maintenance details for `dotagents-backlog-md` beyond the [README](../README.md).

## Scheduling (`launchd`)

`backlog-md-schedule` manages launchd jobs (macOS) so missed runs fire on wake:

- `backlog-md-commit` (nightly at 23:55) or `backlog-md-sync` (login + every 15 minutes when sync is enabled).
- `backlog-md-browser` (web board on `browser.port`, default `6420`, restarted if it exits).
- `backlog-md-cockpit` (DAG Cockpit on `cockpit.port`, default `6421`).

```sh
~/.agents/bin/backlog-md-schedule install    # snapshots current PATH and config.jsonc
~/.agents/bin/backlog-md-schedule status
~/.agents/bin/backlog-md-schedule run
~/.agents/bin/backlog-md-schedule uninstall
```

Rerun `install` after changing `config.jsonc` or moving `node`/`backlog`/`copilot`. Logs live at `~/Library/Logs/backlog-md-commit.log` and `~/Library/Logs/backlog-md-sync.log`.

## Syncing between machines

Synced mode (off by default) keeps `~/Code/tasks` in step across machines via a private git remote.

1. Copy `config.example.jsonc` to `config.jsonc`, set `sync.enabled: true` and `sync.remote` to an empty private repo's SSH URL.
2. Run `~/.agents/bin/backlog-md-sync setup` and `~/.agents/bin/backlog-md-schedule install`.
3. Repeat on each additional machine (`setup` clones when `BACKLOG_CWD` doesn't exist; it won't merge two independent histories).

Behavior:

- Each edit commits with a plain message (`TASK-N Title: From → To`); unreachable remotes leave commits local until the next run.
- **Duplicate IDs** created offline are auto-renumbered locally (updating local `--dep` references); the remote copy keeps its ID.
- **Same-task edits** are merged via Copilot CLI if the result is conflict-free and valid; otherwise rebase aborts for manual `git -C ~/Code/tasks pull --rebase`.

## Delegating to agents

`/sidequest` writes a self-contained brief into a task's Implementation Plan (`Repo:` and `Branch:` headers + goal, starting points, done criteria, limits), then acts on `delegation.mode` in `config.jsonc`:

- `handoff` (default) — prints the repo path and prompt to start an agent manually.
- `launch` — runs `delegation.command` detached in the repo checkout, logging to `~/.local/state/backlog-md/sidequests/`.
- `queue` — adds `delegation.label` (default `agent`) in To Do for an external board watcher (e.g. `docent`).

Override per task with `/sidequest --now`, `--queue`, or `--handoff`. On a watcher machine, schedule `backlog-close-merged` to move Waiting queued tasks to Done once their PR merges (or back to To Do with `agent-failed` if closed unmerged).

## Serving the web board from a fork

To test a Backlog.md fork in the web UI without replacing the installed CLI:

```sh
cd ~/Code/Backlog.md && bun install && bun run build
mkdir -p ~/.local/share/backlog-md/fork && cp dist/backlog ~/.local/share/backlog-md/fork/backlog
# In config.jsonc: "browser": { "executable": "~/.local/share/backlog-md/fork/backlog" }
launchctl kickstart -k "gui/$(id -u)/com.kurtpreston.backlog-md-browser"
```

Clear `browser.executable` and restart the job to revert.
