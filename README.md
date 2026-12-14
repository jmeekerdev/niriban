# niriban

A local-first work tracker for Wayland desktops running [niri](https://github.com/YaLTeR/niri),
[sway](https://swaywm.org) or [Hyprland](https://hypr.land).

niriban watches what you actually do: the focused window, terminal commands, browser
tabs, Claude Code sessions, calls, idle time and screen locks. From these it works out
where your day went, by context and by task, without timers to remember. On top of
that sit a planning board fed by Jira or your own to-do files, gentle check-ins, reminders,
Jira worklogs, and a desktop shell
built around it. Everything stays on your machine, in one SQLite file.

## What it does

**Capture**
- Windows and workspaces over the compositor's IPC (niri, sway or Hyprland, detected at start), and input idle straight from the compositor
  (`ext_idle_notifier_v1`), so video playback or a keep-awake toggle never hides time away.
- Locks and suspends from logind.
- Shell hooks for bash, zsh and fish, and Claude Code hooks. These also work for a sandboxed
  agent user through a write-only shared socket.
- A Chromium extension: the active tab's origin and path, focus, audio, and whether a meeting
  tab holds the mic or camera.
- PipeWire capture, so calls are detected even when the browser hides them.

**Attribution**
- Labels for every stretch of time: `Terminal: niriban`, `SSH: db-03`, `Claude Code: infra`,
  `Web: wiki.corp`, `GitHub: owner/repo`, `Jira OPS-12`, `Meeting: Design review`.
- Tasks taken from ticket workspaces, label rules, the shell environment, URLs and titles.
- Meetings beat focus; idle, lock and suspend credit nothing; low-confidence guesses are marked `?`.
- Your own timers and corrections win over everything, and the raw log is never rewritten.

**Planning, tasks and Jira**
- Open work comes from task sources: Jira Cloud, and plain Markdown checklists or todo.txt
  files you already keep (home, hobby or work). Use either or both.
- List, search and create Jira Cloud tickets.
- `niriban jira open OPS-12` gives a ticket its own named workspace and folder, and opens the
  windows its template lists.
- A daily board (Backlog, Today, In progress, Done) that carries unfinished work over, moves
  tickets to Done in Jira and checks items off in your task files.
- One reviewed worklog per ticket per day, posted to Jira.

**Nudges and reminders**
- Questions only when they help: "you were away 25m, what was it?", "still on OPS-412?",
  "25m on no task", a midday check, cards you keep putting off, stalled tickets, and an
  end-of-day review.
- Break reminders, a no-task reminder, timed reminders, and a daily goal.
- Prompts never appear while you are away, locked, in a meeting, or in quiet hours.

**Interfaces**
- A CLI: `today`, `timeline`, `track`, `tasks`, `jira`, `worklog` and more.
- A web UI served by the daemon, installable as an app:
  - the board and the end-of-day review;
  - a day editor and a week report;
  - a rule editor that previews a rule against the last 7 days;
  - a workspace template editor;
  - reminders.
- [niriban-shell](shell/README.md), a Quickshell desktop shell for Niri:
  - a bar with the current activity and progress toward the goal;
  - a sidebar with the day, tickets and worklogs;
  - a lock screen, notifications, a launcher, a polkit agent and OSDs;
  - dock memory that restores windows when monitors return, and eight themes.
- A live JSON state stream on a Unix socket, for your own bars and widgets.

## Privacy

- **Local only.** The daemon listens on Unix sockets and a loopback HTTP port, with
  separate tokens for the extension and the web UI. Jira is the only outside service it
  talks to, and only if you configure it.
- **What the extension sends.** Only a tab's origin and path: never query strings,
  fragments or page contents. Incognito tabs and domains you list are never reported.
- **Secrets are redacted** from commands and prompts before they are stored: tokens,
  passwords, keys, credentials in URLs, and your own `redact_patterns`.
- **Raw events are deleted** after `retention_days` (90).
- **The agent user** can send shell and Claude events through the shared socket, but it can't
  read anything back.

## How it fits together

```
 compositor IPC, input idle, logind, ────┐
 PipeWire                                │
 shell and Claude Code hooks ────────────┼─► niriban daemon ─► SQLite event log
 browser extension ──────────────────────┘          │
                                               attribution
                                                    │
        ┌──────────────────┬────────────────────────┼──────────────────────┐
     CLI reports     web UI (127.0.0.1)    state.sock (JSON lines)     Jira Cloud
                                          niriban-shell, your bar   (transitions, worklogs)
```

The daemon only appends events. Reports, the board and the live state are all computed from
the log, so a new rule or a correction applies to past days too.

## Quick start

Requirements: Linux and niri (26.04), sway (1.10+) or Hyprland (0.57). For the extension, a Chromium-based
browser. To build from source, Go 1.26.

```sh
CGO_ENABLED=0 go build -o ~/.local/bin/niriban ./cmd/niriban
niriban init && systemctl --user daemon-reload && systemctl --user enable --now niriban
eval "$(niriban shell-init zsh)"   # bash: same; fish: niriban shell-init fish | source
niriban doctor
niriban today
```

On NixOS, use the flake's NixOS and home-manager modules, or `fetchTarball` without flakes;
[INSTALL.md](INSTALL.md) covers both, plus other distros, the extension, the agent user,
upgrades and troubleshooting.

## Commands

| Command | Does |
|---|---|
| `daemon` | run the tracking service (normally a systemd user unit) |
| `init` | write the default config, the extension token and the systemd user unit |
| `doctor` | check that every component is installed and reporting |
| `shell-init bash\|zsh\|fish\|claude` | print shell hook code, or Claude Code hook settings |
| `emit shell\|idle\|claude` | send an event from a hook (silent, always exits 0) |
| `events` | print raw recorded events (`-since`, `-source`) |
| `today`, `timeline` | where a day's time went, by context and task, or in order (`-date`) |
| `month [YYYY-MM]` | each day's total for a month (`-json` for every day) |
| `track start\|stop\|add` | your own timer, or add or correct past time |
| `tasks [done KEY]` | open items from Jira and your task files; mark one done |
| `jira mine\|search\|create\|open\|close` | tickets and ticket workspaces |
| `worklog [post]` | review a day's ticket time and log it to Jira |
| `reminders [set]` | show or replace the daily goal and reminders (JSON) |
| `nudge answer` | answer a prompt from a script |
| `state` | stream the live state as JSON lines (`-once`) |
| `web` | print or `-open` the web UI's sign-in link (`-view week`, …) |
| `version` | print the version |

## Documentation

| | |
|---|---|
| [INSTALL.md](INSTALL.md) | install on NixOS (flakes or not) or any distro; extension, agent user, upgrades, troubleshooting |
| [USAGE.md](USAGE.md) | how time is labelled, corrections, Jira, task files, web UI, reminders, prompts, live state, all configuration |
| [shell/README.md](shell/README.md) | niriban-shell: features, key bindings, settings, dock memory, development |

## Development

```sh
nix develop                       # go, gopls, node, quickshell, sway, grim, chromium, zsh, fish, swayidle, …
go test -race ./...
node --test extension/*.test.mjs
node --test internal/web/tests/*.test.mjs
(cd shell && node --test tests/*.test.mjs)
nix build                         # static binary in result/bin/niriban
nix flake check                   # Go, extension, shell and web UI tests, and both packages
nix develop .#live -c scripts/wm-live-test.sh   # the compositor backends against real sway, niri and Hyprland
```

The live test starts each compositor headless in a throwaway runtime directory (niri and Hyprland
nested in a headless mutter, which needs a GPU render node), so it never touches your session.

Without Nix: `CGO_ENABLED=0 go build -o bin/niriban ./cmd/niriban`.

| Path | Contents |
|---|---|
| `cmd/niriban` | the CLI, one file per command |
| `internal/wm` | the window model and focus collector, with a backend per compositor (`niri`, `sway`, `hyprland`) |
| `internal/collect` | idle, logind and PipeWire collectors |
| `internal/ingest`, `internal/event`, `internal/store` | socket and HTTP intake, event schema and redaction, SQLite |
| `internal/attrib` | turning events into labelled segments with tasks |
| `internal/live`, `internal/report` | the state stream, day and week totals, CLI reports |
| `internal/nudge`, `internal/remind` | prompts and reminders |
| `internal/tasks` | task sources for the board: Jira, Markdown and todo.txt files |
| `internal/jira`, `internal/worklog`, `internal/ticketws` | Jira client, worklog drafts and sync, ticket workspaces |
| `internal/web` | the web UI: Go API, plain JavaScript front end with its logic in `static/lib/` |
| `extension/` | the browser extension |
| `shell/` | niriban-shell (QML, with its logic in `lib/*.mjs`) |
| `nix/` | packages, and the NixOS and home-manager modules |

### Releasing

Every push to `main` is a tagged release, so NixOS machines can pin a tag. Commit your work, then:

```sh
scripts/release.sh            # 0.1.0 -> 0.1.1; or: minor, major, or an explicit X.Y.Z
```

The script bumps `VERSION`, commits, tags `vX.Y.Z`, and pushes `main` and the tag together.
It refuses a dirty tree, a branch other than `main`, or a `main` that is behind `origin`.
`niriban version` and the Nix packages report the version from `VERSION`.

## License

MIT, see [LICENSE](LICENSE).
