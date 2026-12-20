# dotagents-backlog-md

A [dotagents](https://github.com/KurtPreston/dotagents) plugin for tracking all work in one [Backlog.md](https://github.com/MrLesk/Backlog.md) board at `~/Code/tasks`, with agent rules, skills, background sync, and a local DAG Cockpit UI.

## Setup

```sh
brew install backlog-md
npm install -g @github/copilot   # then run `copilot login` once
cd ~/Code/dotagents && ./install.sh --add https://github.com/KurtPreston/dotagents-backlog-md.git
~/.agents/bin/backlog-md-schedule install
```

The board is a git repository made with `backlog init`, with the columns `To Do`, `In Progress`, `Waiting`, and `Done`. Waiting holds tasks whose next step belongs to someone else, such as a pull request in review.

Add `export BACKLOG_CWD=~/Code/tasks` to `~/.localrc` so plain `backlog` commands use the board from any folder. Prefix `BACKLOG_CWD=.` to use a repository's own board instead. Agent shells and launchd jobs don't load `~/.localrc`, so the rule has agents pass `BACKLOG_CWD` themselves.

Each machine's settings, such as ports, sync, and delegation, go in `config.jsonc`, copied from `config.example.jsonc`. Git ignores it.

## Usage

```sh
backlog task list --plain   # text list by column
backlog board               # terminal Kanban board
```

`backlog-md-schedule install` also keeps two local web apps running:

- The Backlog.md web board, at http://localhost:6420/board.
- The DAG Cockpit opens to [Queue](http://127.0.0.1:6421/queue) for unblocked work first. Bookmark [Chains](http://127.0.0.1:6421/chains) or [Graph](http://127.0.0.1:6421/graph) to open directly to task dependencies. Rebuild it after editing with `~/.agents/bin/backlog-md-cockpit --rebuild`.

## Skills

- `/task`: pick up one task and take its next step.
- `/backlog-triage`: clear out last week's Done tasks, check on agent work, and decide what to do with each Waiting task.
- `/sidequest`: hand a task to an agent by writing it a brief.
- `/campaign`: run work too big for one pull request as waves of agent tasks.
- `/weekly-review`: look back at the week and suggest changes to habits and tooling.

If you run a read-only campaign dashboard for this board, set
`campaign.dashboardPort` in `config.jsonc` to its loopback port. After
queueing or resuming, `/campaign` links to `/campaigns/{parentID}` and
reads `GET /api/campaigns/{parentID}/summary` once. The service should
return a short `text/plain` line only when current. Leave the port unset
to skip both. Monitoring and delegation work the same either way.

## More

- [docs/operations.md](docs/operations.md): scheduled jobs, syncing between machines, delegation modes, and serving the board from a fork.
- [docs/best-practices.md](docs/best-practices.md): design decisions to read before changing this plugin.

Each `tests/run-*` script runs one script's tests against temporary boards, in a few seconds.

