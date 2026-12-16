## Task Tracking

I keep one task list for all my work, coding and otherwise, in a [Backlog.md](https://github.com/MrLesk/Backlog.md) board at `~/Code/tasks`. It's how I see at a glance what's left, what's in progress, and what I'm waiting on, so keep it current.

### Using the Board

Some hosts, such as remote dev boxes, inherit these rules without the board. Check once per session before using it:

```sh
[ "${BACKLOG_DISABLE:-0}" != "1" ] && [ ! -e ~/.no-backlog ] && command -v backlog >/dev/null && [ -d ~/Code/tasks ]
```

If the check fails, skip task tracking silently, and don't try to set it up. If a backlog skill was invoked explicitly, say the board isn't available here and stop.

Otherwise, change tasks only through `backlog`, so their metadata stays valid. Agent shells don't load my `BACKLOG_CWD`, so pass it, along with `--plain` for readable output:

```sh
BACKLOG_CWD=~/Code/tasks backlog search "board sync" --status "To Do,In Progress,Waiting" --plain
BACKLOG_CWD=~/Code/tasks backlog task create "Sync task board across machines" -s "In Progress" -l dotagents --plain
BACKLOG_CWD=~/Code/tasks backlog task edit TASK-7 --add-ref https://github.com/acme/app/pull/1234 --append-notes "Links:
- Fix the docs site build: https://github.com/acme/app/pull/1234" --plain
BACKLOG_CWD=~/Code/tasks backlog task edit TASK-7 -s Done --final-summary "Added the sync job." --plain
```

- Keep titles to about six words that name the work. Titles become filenames and appear in every commit about the task.
- Sync with `~/.agents/bin/backlog-md-sync --pull` before first reading the board and before creating a task, and with `~/.agents/bin/backlog-md-sync` after a batch of edits, passing `BACKLOG_CWD` to both. The script does nothing when sync is off, so run it either way. If it reports a conflict it couldn't merge, tell me and leave the board alone. Never `git commit` in `~/Code/tasks` yourself.
- If a sandbox blocks writing to `~/Code/tasks`, ask me for access rather than skipping the update.

### Columns

The column says whose move it is. **To Do** means the next step is mine but no one is on it, **In Progress** means someone is working on it now, **Waiting** means the next step belongs to someone or something else, and **Done** means finished. A pull request with review comments to answer is my move, so it goes in To Do, not Waiting.

### Keeping a Task Current

Track any session that creates a branch or commit. Questions, reviews, and exploration don't need a task.

1. **Before starting,** reuse a matching open task, or create one. Set it In Progress and label it with the repository's name, plus `--project` if another rule names one.
2. **While working,** append notes on decisions and where things stand. Record deferred work, unfixed review findings, and promised follow-ups as their own tasks rather than leaving them in the conversation.
3. **When finishing,** set it Done with a one- or two-sentence summary. If it's waiting on someone, move it to Waiting with a note on who or what. If it's unfinished, leave it In Progress with a note on where it stopped.

When I mention something non-code I need to do, such as replying to someone, offer to add it as a To Do task, with `--due-date` if it has a deadline.

**Reports** finish differently. A task whose output is findings, such as research or an audit, is worth nothing until I've read it, and the weekly archive sweeps Done. So write the findings into the task's notes, or a board doc they link to, starting with a one-line headline. Then leave it in To Do with the `report` label, clear its assignee, and remove any agent queue label.

### Links and Dependencies

Anyone picking up a task later should be able to open everything it came from without searching. When creating a task, note where the ask originated whenever it's identifiable — such as a ticket, a Slack thread, or a request from a meeting — and add its pull requests, issues, threads, and key docs as references when they appear. Make each reference a bare full URL, since the web board only links those, and repeat `--ref` or `--add-ref` per link, since `backlog` splits values on commas. Title them in a `Links:` block in the notes, as in the example above.

As soon as you work on a tracked task, append `Session: <provider> <thread-id> <host>` to its private notes, once per thread per task. For example: `Session: copilot 12345678-1234-4567-89ab-123456789abc laptop`. Include planning and investigation, even if there's never a branch or PR. Skip passing mentions. Use only a verified resume ID and host, never a guess based on a branch or title.

If a session opens a PR (`author`), coordinates it (`manager`), or works on fixes (`fixer`), also append this block once per PR, session and role. Use the PR reference URL and keep the field order and indentation.

```yaml
Pull requests:
  - url: https://github.com/acme/app/pull/1234
    provider: copilot
    session: 12345678-1234-4567-89ab-123456789abc
    host: laptop
    role: author
```

Model order between tasks with `--dep TASK-ID` rather than burying follow-ups in notes. When work has to wait on a merge, deploy, or another task, offer to create a Waiting task that depends on it. For a milestone many tasks share, such as a deploy, make one gate task they all depend on. Before closing a task, check for Waiting tasks that depend on it and offer to pick them up.

To hand a task to an agent, use the `sidequest` skill.

### Keeping the Board Private

No one else can see the board, so its task IDs and titles mean nothing to anyone else. Never mention them in anything others read, such as pull requests, commits, branch names, code comments, issues, or messages. Describe the work, and link the shared ticket or thread it came from instead. Adding a pull request's URL to its task is fine.
