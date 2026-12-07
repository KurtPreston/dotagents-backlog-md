# Operations

Setup and maintenance details for `dotagents-backlog-md` beyond the [README](../README.md).

## Scheduling (`launchd`)

`backlog-md-schedule` uses launchd rather than cron, so a run missed while the Mac sleeps happens on wake. A missed or failed run loses nothing, since the next one commits every change since the last.

- `backlog-md-commit` runs nightly at 23:55 and commits the day's changes with a message Copilot CLI writes. When sync is on, `backlog-md-sync` runs instead, at login and every 15 minutes.
- `backlog-md-browser` serves the web board on `browser.port` (default `6420`) and restarts if it exits.
- `backlog-md-cockpit` serves the DAG Cockpit on `cockpit.port` (default `6421`).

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

- Each change gets its own plain commit, such as `TASK-6 Board-sync: To Do → In Progress`. An unreachable remote isn't an error; commits wait for a later run.
- Backlog.md's `remote_operations` setting is on, so new task IDs account for tasks other machines pushed.
- **Duplicate IDs** from two machines working offline: the remote's copy keeps its ID, and the local one moves to the next free ID, along with local tasks that depend on it. This is the one place the plugin edits task files directly.
- **The same task edited on two machines:** Copilot CLI merges the file, keeping both sides' notes. The result is used only if it has no conflict markers and Backlog.md can still read it.
- **Anything else** aborts the rebase, so the board keeps this machine's version, and the script names the files to resolve with `git -C ~/Code/tasks pull --rebase`.

## Delegating to agents

`/sidequest` writes a self-contained brief into a task's Implementation Plan (`Repo:` and `Branch:` headers + goal, starting points, done criteria, limits), then acts on `delegation.mode` in `config.jsonc`:

- `handoff` (default) — prints the repo path and prompt to start an agent manually.
- `launch` — runs `delegation.command` detached in the repo checkout, logging to `~/.local/state/backlog-md/sidequests/`.
- `queue` — adds `delegation.label` (default `agent`) in To Do for an external board watcher (e.g. `docent`).

Override the mode for one task with `/sidequest --now`, `--queue`, or `--handoff`. Only `queue` adds the label, so a watcher never starts a second agent on a task that was launched or handed off. Turn on sync so a watcher sees tasks queued on other machines.

A watcher usually leaves a finished task in Waiting with its pull request, and nothing moves it when the pull request merges, so tasks that depend on it would wait forever. Schedule `backlog-close-merged` on the watcher's machine. It moves those tasks to Done once their pull request merges, or back to To Do with `agent-failed` if it closed unmerged. It uses the `gh` account that `github.accounts` in `config.jsonc` names for the repository's owner.

## Serving the web board from a fork

To test a Backlog.md fork in the web UI without replacing the installed CLI:

```sh
cd ~/Code/Backlog.md && bun install && bun run build
mkdir -p ~/.local/share/backlog-md/fork && cp dist/backlog ~/.local/share/backlog-md/fork/backlog
# In config.jsonc: "browser": { "executable": "~/.local/share/backlog-md/fork/backlog" }
launchctl kickstart -k "gui/$(id -u)/com.kurtpreston.backlog-md-browser"
```

Clear `browser.executable` and restart the job to revert.
