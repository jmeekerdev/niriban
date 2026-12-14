# Using niriban

How niriban decides where your time went, how to correct it, and everything built on top:
Jira and task files, the web UI, reminders, prompts and the live state stream. For setup, see
[INSTALL.md](INSTALL.md); for the desktop shell, [shell/README.md](shell/README.md).

- [Where the time went](#where-the-time-went)
- [Correcting time](#correcting-time)
- [Jira](#jira): [workspace templates](#workspace-templates), [worklogs](#worklogs)
- [Task files](#task-files)
- [Web UI](#web-ui)
- [Goal and reminders](#goal-and-reminders)
- [Prompts](#prompts)
- [Live state](#live-state)
- [Configuration](#configuration): [label rules](#label-rules)
- [Files](#files)

## Where the time went

```sh
niriban today                 # by context and by task (-date YYYY-MM-DD|yesterday)
niriban month                 # each day's total for this month, or a given YYYY-MM (-json for every day)
niriban timeline              # the same as ordered segments; runs shorter than -brief (1m) fold together
niriban timeline -json        # every segment, unfolded
niriban events --since 10m    # the raw events behind them (-source wm|idle|shell|browser|claude|…)
```

niriban credits the window you have focused, labelled from what it knows about it:

- **Terminals** by the newest command in them, matched to the window through the process tree: its git
  repository, else its directory, e.g. `Terminal: niriban`. A running `ssh` shows as `SSH: db-03`.
- **Claude Code** sessions by their repository, e.g. `Claude Code: niriban`.
- **Browsers** by the active tab's site: Jira (with the ticket key), Slack, Outlook mail and calendar,
  SharePoint, GitHub, Teams, else the domain, e.g. `Web: wiki.corp`.
- **Other apps** by their app id, e.g. `App: org.gnome.Nautilus`.
- **Meetings**: a meeting-site tab holding the mic or camera, an app recording through PipeWire, or a
  call's sound, labelled `Meeting: …`. A meeting wins over whatever window has focus.
- **Your rules** override the label or task of any window (see [Label rules](#label-rules)).

A window's task is a Jira key: from a ticket workspace (every window on a workspace named like `OPS-12`
counts toward that ticket), else a rule, else `NIRIBAN_TASK` in the shell's environment, else a key in the
tab's URL or the window title. Your own timers and corrections beat all of this. Time stops counting while
you are idle (no input for `idle_timeout`), locked or asleep, or when nothing was heard for `dead_gap`.
Contexts shorter than `min_report_minutes` fold into "small stuff" in `today`.

Labels ending in `?` are low confidence. For example, the browser window's title
did not match a reported tab, or a meeting was detected only from audio.
Work in another user's windows or shells, such as the agent user, is labelled with that
user's name, e.g. `Claude Code: infra (ai)`. When such time exists, `today` adds a "By user"
section. Times count focused time only; an agent working in the background is not credited.

## Correcting time

Your own word beats everything niriban observes, including idle, lock and time the
daemon was down. Corrections are new events; the raw log is never rewritten.

```sh
niriban track start -meeting Vendor call   # a timer from now; -task OPS-12 sets the task
niriban track stop
niriban track add -from 13:00 -to 13:45 -task OPS-12 Code review   # an earlier span (HH:MM is today)
niriban track add -from "2026-12-07 16:00" -to "2026-12-07 16:30" -ignore   # count nothing there
```

Where entries overlap, the newest wins. A running timer survives daemon restarts until you stop it.
The shell's sidebar does the same from **Track time** and the Recent list.


## Jira

niriban can list, search and create Jira Cloud tickets, and give a ticket a workspace of its own.
Make an API token at <https://id.atlassian.com/manage-profile/security/api-tokens>, store it
in a file only you can read (or as a sops-nix/agenix secret), then add to `config.toml`:

```toml
[jira]
url             = "https://acme.atlassian.net"
email           = "you@acme.com"
token_file      = "~/.config/niriban/jira-token"
default_project = "OPS"                # tickets created from niriban go here
workspace_root  = "~/work"             # each ticket gets a folder: ~/work/OPS-12
ai_user         = "ai"                 # optional: also open a terminal as this user
```

```sh
niriban jira mine                      # your open tickets
niriban jira search backup jobs        # open tickets not assigned to you; a key like OPS-7 finds that one
niriban jira create Rotate the keys    # a new ticket in default_project (-project to override), assigned to you
niriban jira open OPS-12               # the ticket's workspace (see below)
niriban jira close OPS-12              # drop the ticket name from its workspace
```

On niri, a ticket workspace is one of the focused monitor's empty workspaces, given the ticket's
name; on sway and Hyprland it is a new workspace of that name. niri keeps a named workspace even
when it's empty, so there, when the last window on a ticket's workspace closes (or moves away), the
daemon removes the name and niri drops the workspace once you leave it. sway and Hyprland drop
empty workspaces by themselves, and `jira close` renames one that still has windows to the lowest
free number. A new ticket workspace is left alone until its first window opens. Only
workspaces named like a ticket key are touched; set `remove_empty_workspaces = false` under
`[jira]` to keep them.

`jira open` creates `<workspace_root>/OPS-12`, names your focused monitor's empty workspace
`OPS-12`, switches to it and runs each `launch` command there. If the workspace already
exists, it switches to it and reopens what you closed: every `launch` command if the workspace
is empty, otherwise only those whose window is gone. niriban remembers which window each command
opened until you log out. A command that opened no window of its own (such as `xdg-open` adding a
tab) is only rerun on an empty workspace. Every window on a workspace named after a ticket counts
toward that ticket, whatever it shows, though meetings and your own timers still win. So does
sitting on the workspace with no window focused, shown as "Workspace OPS-12".

`launch` is a list of commands, with `{key}`, `{url}`, `{dir}` and `{ai_user}` filled in.
They start one at a time: each gets up to 10 seconds to open its window on the workspace before
the next starts, so the windows line up left to right in the order you list them.
Commands that use `{ai_user}` are skipped while `ai_user` is empty. The default is:

```toml
launch = [
  ["xdg-open", "{url}"],
  ["alacritty", "--working-directory", "{dir}"],
  ["alacritty", "--working-directory", "{dir}", "-e", "sudo", "-iu", "{ai_user}", "--", "sh", "-c", "cd '{dir}' && exec \"$SHELL\" -l"],
]
```

- **Browser:** `xdg-open` adds a tab to a browser that is already running, which may be on
  another workspace. Name your browser instead so the ticket gets a window of its own, e.g.
  `["brave", "--new-window", "{url}"]`.
- **Terminal:** use your own terminal's working-directory flag: `foot -D {dir}`,
  `kitty -d {dir}` or `ghostty --working-directory={dir}`.
- **AI user:** the agent user needs access to the ticket folder. Keep `workspace_root` outside
  your home directory, or grant access with a default ACL:
  `setfacl -m u:ai:rwx,d:u:ai:rwx ~/work` (plus `setfacl -m u:ai:x ~`).

### Workspace templates

To open different windows for different kinds of ticket, add templates in
`~/.config/niriban/templates/`, one TOML file each (or use the web UI's **Templates** page):

```toml
# ~/.config/niriban/templates/db.toml
name     = "DB maintenance"
projects = ["OPS"]          # tickets in these projects use it
key_regex = "^OPS-(1|2)"    # or tickets whose key matches (wins over projects)
launch = [
  ["brave", "--new-window", "{url}"],
  ["foot", "-e", "ssh", "db-03"],
  ["foot", "-D", "{dir}"],
]
```

`jira open KEY` uses the template whose `key_regex` matches the key, else one listing its project
(on a tie, the first by file name), else `jira.launch`. `jira open -template db KEY` picks one by
file name. `launch` works exactly as above, with the same placeholders. `niriban doctor` warns
about template files it can't read.

### Worklogs

niriban logs your ticket time to Jira, one worklog per ticket per day, after you review it.
Time counts toward a ticket the same way `today` shows it under **Tasks**. Time on no ticket
is not logged.

```sh
niriban worklog                        # today's draft: each ticket's time, rounded, and what Jira already has
niriban worklog -date yesterday        # another day (YYYY-MM-DD works too)
niriban worklog -json | niriban worklog post   # log the draft as it stands
```

Usually you review in the shell instead: the sidebar's **Worklog** card (or
`niriban-shell ipc call shell worklog`) lists each ticket for today or yesterday. Adjust the
time and comment, switch off what you don't want sent, then **Log to Jira**.

- **Time:** rounded to the nearest `worklog_round_minutes` (15 by default), so a ticket with
  less than half of that gets nothing unless you raise it.
- **Comment:** the ticket's top three contexts, e.g. `Terminal: backups; Web: vault docs`. Once
  posted, your edited comment is kept on later reviews.
- **Once per day:** each worklog carries a `niriban` property holding its day. Posting again
  updates that worklog instead of adding another, and setting the time to 0 removes it.
  Worklogs you add in Jira itself are left alone; the review shows them as "logged by hand" so
  you can avoid counting time twice.
- **Started at** is the first moment that day the ticket got time.

`doctor` checks that the token file is readable. The shell's sidebar shows the same tickets,
with buttons to open a ticket's workspace or start a timer on it.

## Task files

Not everything lives in Jira. niriban can also take open items from plain-text files you already keep:
a Markdown checklist (a file ending `.md`) or a [todo.txt](https://github.com/todotxt/todo.txt) file (`.txt`).
List them under `[tasks]` in `config.toml`, in place of Jira or beside it:

```toml
[tasks]
files = ["~/notes/todo.md", "~/todo.txt"]
```

- In Markdown, every unchecked `- [ ] item` (or `*`/`+`) is an open item, nested or not. The nearest heading
  above it is shown beside it, so `## Garden` groups the items under it. Checked items (`[x]`) are skipped.
- In todo.txt, every line not starting `x ` is open. A priority like `(A)` is shown beside it; a creation date is
  dropped from the title; `+project` and `@context` stay in it.
- Each item gets a key made from its text, like `#prune-the-roses`; a repeated title gets `-2`, `-3`. Editing an
  item's text gives it a new key, so time already logged stays with the old one.

On the board these items sit in the backlog next to your Jira tickets. Starting one starts a timer credited to its
key (it has no workspace), and marking it Done checks it off in the file: `[ ]` becomes `[x]`, and a todo.txt line
gets `x` and today's date, its priority kept as `pri:A`. The file is rewritten in place, through a symlink if it
is one; the rest of it is left exactly as it was. Set `finish_on_done = false` under `[tasks]` to leave the files
alone. Edits you make to a file show on the board the next time it loads.

```sh
niriban tasks                     # open items from Jira and every task file, with their keys
niriban tasks -json
niriban tasks done '#prune-the-roses'   # check it off (or move a Jira ticket to Done) now
```

Quote a `#key` in the shell, as `#` starts a comment. `doctor` reads each file and says how many items are open.

## Web UI

The daemon serves a web UI on the same loopback address as the extension endpoint
(`http_addr`, default `127.0.0.1:47321`). It is behind its own token in
`~/.config/niriban/web-token`, so it is readable only by your user:

```sh
niriban web          # prints the sign-in link
niriban web -open    # opens it in the default browser
niriban web -open -view week   # straight to a page: board, day, week, review, rules, templates or reminders
niriban web -open -view day/2026-12-01   # the day or week view at a date
```

The link sets a cookie that lasts a year. For an app window, open the link in Brave and install the
page as an app: use the install button at the right end of the address bar.
After that the app opens straight to the board. If the cookie is ever cleared, open the link again.

- **Board:** has four columns.
  - Backlog: your open Jira tickets, open items from your [task files](#task-files), and items you add.
  - Today, In progress and Done.
  - Drag cards between columns, or use their buttons.
  - Starting a ticket opens its workspace, as `niriban jira open` does. Starting a task-file item or an ad-hoc
    item starts a timer on it.
  - A planned card moves to In progress by itself once it has time today.
  - Unfinished cards carry over to the next day and show how many days they have been carried.
  - Marking a ticket's card Done also moves the ticket to Done in Jira. It uses the transition to the status
    named Done, or else the first one to a Done-category status. If Jira refuses, for example when the workflow
    needs an In Review step first, the card is still done locally and the board shows why. Set
    `finish_on_done = false` under `[jira]` to keep Done local. Reopening a card doesn't touch Jira.
  - Marking a task-file item Done checks it off in its file, unless `finish_on_done = false` under `[tasks]`.
- **Review** (`niriban web -open -review`): the end-of-day review. It lists today's unfinished planned cards with
  their time, each with **Done** or **Carry over**; **Finish review** clears the end-of-day prompt.
- **Day:** shows any day's timeline, with neighbouring segments joined and brief switches folded.
  **Edit** or **Add** credits a span by hand (relabel, set a ticket, mark it a meeting, or ignore it), exactly as
  `niriban track add` does; the original events are untouched.
- **Week:** totals for each day of a week, split into focus, meetings and drop-ins/1:1s. Drop-ins/1:1s is time
  you answered "people" for in an away prompt. Below that is time by task for the week, and a list of today's cards
  that have been carried over three or more days. Click a day to open it in the Day view. **Week** in the Day
  view jumps back. Links like `#week/2026-12-01` and `#day/2026-12-01` open a given date.
- **Rules:** edits your label rules (see [Label rules](#label-rules)). Add a rule, or start one from a window:
  **Make a rule** in the list of the last 7 days' windows, or **Rule…** on a row in the Day view. While you edit,
  the page shows which windows the rule decides and what saving would change, replayed over the last 7 days.
  **Save** writes `~/.config/niriban/rules.toml` and takes effect at once everywhere, past days included. Rules
  from `config.toml` are listed read-only and run first.
- **Templates:** edits workspace templates (see [Workspace templates](#workspace-templates)). Each window is one
  command line, written as in a shell. The preview fills in the placeholders for a ticket key you type, shows the
  windows as columns left to right, and says which template that ticket would really get. **Open KEY with this
  template** opens a saved template's workspace to try it. `jira.launch` from `config.toml` is shown read-only as
  the fallback.
- **Reminders:** the daily goal and the reminders, shared with niriban-shell (see [Goal and reminders](#goal-and-reminders)).
- **The top bar** shows what is being credited, or "Away since 10:42 · last on …" while you are away. It also has a
  **Start timer** button (for example for a meeting away from the desk; a timer keeps crediting while you are locked
  or asleep), today's total with a bar toward the daily goal, and the next timed reminder.

## Goal and reminders

The daemon keeps the daily goal and the reminders in `~/.config/niriban/reminders.toml`:

- a break reminder after `break_after_min` (90) minutes of work, repeated every `break_repeat_min` (20); being away
  `away_reset_min` (5) minutes counts as a break;
- a reminder after `no_task_after_min` (45) minutes with no task (meetings count as a task);
- reminders at set times, e.g. a stand-up at 09:45 on weekdays.

Edit them on the web UI's **Reminders** page, in niriban-shell's settings, with `niriban reminders set`, or by hand;
a change applies at once everywhere. Set a minutes value to 0 to turn that reminder off.

```toml
daily_goal_hours = 6.0
break_after_min = 90
break_repeat_min = 20
away_reset_min = 5
no_task_after_min = 45

[[timed]]
  at = "09:45"
  text = "Stand-up"
  days = [1, 2, 3, 4, 5]   # 0 is Sunday; leave out for every day
  action = "today"         # optional: offer to open the day's plan
```

When a reminder is due, niriban-shell shows it as a notification. Without the shell, the web UI shows it at the
top of the page. Click **Notify me** there and the browser also notifies you while the page is in the background,
for prompts too. The page has to be open, as a tab or as an installed app. When niriban-shell is running, the
browser doesn't notify, so nothing is shown twice. Reminders that fired show for 15 minutes in the state stream's
`alerts`. Upgrading from a shell that kept these settings in `shell.json` moves them over once.

## Prompts

niriban never asks while you are away, locked, in a meeting or in quiet hours. Two questions come when something
happens:

- **You were away 25m (10:00–10:25)** on your return from 5–60 minutes idle or asleep during the working day, and
  after every unlock of a minute or more however long it was (`lock_min`). **Drop-in / 1:1** or **Meeting** asks
  for an optional title and how much of the time to log, counted from when you left, then logs it as
  "Meeting: Design review". **Break** and **Ignore** leave it uncredited. If you were on a ticket before, **Resume**
  reopens its workspace. The question lapses 30 minutes after you return.
- **End of the day** after `day_end`, while today's plan still has open cards: **Review** opens the board's review,
  **Not today** dismisses it.

The rest are check-ins and plan prompts during the working day. Only one shows at a time, for 30 minutes at most,
and the next waits `gap` (45 minutes) after the last was answered or lapsed. Each offers **Later** (ask again after
the gap) and **Not today** (no more of them today), and one you ignore is not repeated.

- **Still on OPS-412? 2h 05m since 09:00** after `check_long` on one task, allowing breaks under 5 minutes. **Yes**
  is all it needs; **No** opens the day view, to edit the timeline if needed.
- **25m on no task** after `check_untasked` with no task credited and no timer running. The tickets on today's plan
  or worked on today are one-click answers that credit the stretch to that ticket. **Something else** opens the day
  view, and **Not task work** stops this question for the day. **Make a rule** opens the rule editor with a draft for
  the window most of the stretch was spent in; give it a ticket or label and save, and it applies to this stretch and
  from then on.
- **Midday check: 3 planned, 1 touched, ~4h left** once a day at `midday` (or 3 hours before `day_end`, if that is
  earlier) while planned cards are untouched. **Replan** opens the board.
- **Put off 4 days: OPS-7 Rotate keys** for a card carried over 3 or more times and not touched today. **Do it
  first** moves it to the top of today's plan, **Drop** drops it, and **Keep** stops asking until it is put off
  three more times.
- **Untouched for 5 days: OPS-9** for an open ticket worked on in the last 30 days but not for `stalled_days`,
  unless today's plan has it. **Plan today** adds it to the plan, **Drop** drops it, and **Keep** stops asking until
  you work on it again.

They show in the shell under the bar (hidden in Do Not Disturb) and at the top of the web UI. Answers are events,
so a prompt answered in one place disappears everywhere; from a script, `niriban nudge answer [-note TEXT] [-min N] ID CHOICE` with the
`id` and a choice from the prompt in the state stream's `prompts`.

## Live state

The daemon streams what it is crediting right now as JSON lines on
`$XDG_RUNTIME_DIR/niriban/state.sock`, for status bars and widgets:

```sh
niriban state --once      # the current state; without --once, a new line on each change
```

```json
{"at":"…","day":"2026-12-07",
 "current":{"label":"Terminal: niriban","task":"OPS-412","confidence":"high","since":"…","sec":840},
 "today":{"tracked_sec":13500,"meeting_sec":1800,
          "contexts":[{"name":"Terminal: niriban","sec":5400}],"tasks":[{"name":"OPS-412","sec":7200}]}}
```

`current` is `null` while you are away, idle or locked. It also carries `user` for another
user's window, `meeting: true` during a call and `manual: true` for time you tracked yourself. `prompts`, when present,
lists the open questions (see Prompts), each with its `id`, `kind` and the `choices` to answer with. `reminders` holds
the goal and reminder settings, `upcoming` today's timed reminders still to come, `alerts` the reminders fired in the
last 15 minutes, and `shell: true` means niriban-shell is attached (it sends `hello shell` on the socket). The totals match `niriban today`. A line
is sent only when something changes: about a second after new events, and every 15 seconds
while time is being credited.
Attribution can be revised: an idle period found later removes time that the stream showed earlier.


## Configuration

`~/.config/niriban/config.toml`. Every key is optional; these are the defaults:

```toml
http_addr            = "127.0.0.1:47321"   # extension endpoint and web UI; must be a loopback address
compositor           = "auto"              # auto | niri | sway | hyprland | none (records no windows)
idle_source          = "auto"              # auto | wayland | swayidle | none
idle_timeout         = "2m0s"              # no input for this long counts as away
heartbeat_interval   = "1m0s"
title_debounce       = "5s"                # max rate for recording title-only changes
retention_days       = 90                  # raw events older than this are deleted
min_report_minutes   = 10                  # contexts shorter than this fold into "small stuff" in `today`
dead_gap             = "3m0s"              # a gap between events longer than this counts as off
swayidle_command     = ["swayidle", "-w"]  # used when idle_source is swayidle, or auto without input idle
pipewire_command     = ["pw-dump", "--monitor", "--no-colors"]  # mic/camera capture; [] disables
meeting_url_patterns = ['^https://teams\.microsoft\.com/', '^https://teams\.cloud\.microsoft/', '^https://app\.slack\.com/']
redact_patterns      = []                  # extra regexes redacted from commands and prompts
browser_app_ids      = ["brave", "chromium", "google-chrome", "chrome-", "microsoft-edge", "vivaldi", "firefox"]
terminal_app_ids     = ["foot", "kitty", "Alacritty", "org.wezfurlong.wezterm", "com.mitchellh.ghostty",
                        "org.gnome.Console", "org.gnome.Ptyxis", "konsole", "xterm"]   # app_id prefixes
jira_projects        = []                  # e.g. ["OPS"]; empty accepts any KEY-123 except common noise (UTF-8, SHA-256)

[jira]                                     # off until url is set; see "Jira" above
issue_type           = "Task"
workspace_root       = "~/work"
worklog_round_minutes = 15                 # worklogs round each ticket's day to the nearest this
remove_empty_workspaces = true             # drop a ticket workspace once its last window closes
finish_on_done       = true                # Done on the board moves the ticket to Done in Jira

[tasks]                                    # see "Task files" above
files                = []                  # Markdown checklists (.md) or todo.txt files (.txt); ~/ allowed
finish_on_done       = true                # Done on the board checks the item off in its file

[nudges]
enabled              = true
away_min             = "5m"                # ask about absences this long...
away_max             = "1h0m0s"            # ...up to this long
lock_min             = "1m0s"              # after an unlock: ask from this long, with no upper limit (0 = as above)
day_start            = "08:00"             # absences are asked about only between these
day_end              = "17:00"             # the end-of-day review is offered from here
gap                  = "45m0s"             # between check-ins and plan prompts
# quiet_start        = "12:00"             # no prompts at all from here...
# quiet_end          = "13:00"             # ...until here (none by default)
midday               = "13:00"             # the drift check; "00:00" turns it off
check_long           = "2h0m0s"            # "still on it?" after this long on one task; "0s" turns it off
check_untasked       = "20m0s"             # "what was this?" after this long on no task; "0s" turns it off
stalled_days         = 3                   # an open ticket untouched this many days is stalled; 0 turns it off
```

### Label rules

Rules run before the built-in labels, and the first match wins. `app_id`, `url`
and `title` are regexes, and every one you give must match. For a browser window,
`url` and `title` are the active tab's; for other windows, `title` is the
window title. In `label` and `task`, `$1`, `$2`, … are the capture groups,
numbered across `app_id`, then `url`, then `title`.

```toml
[[rules]]
app_id = '^org\.keepassxc'
ignore = true                      # never credit this window

[[rules]]
url   = '^https://wiki\.corp/spaces/(\w+)'
label = "Wiki: $1"

[[rules]]
title = 'db-maintenance'
task  = "OPS-412"                  # keep the built-in label, set the task
```

Unknown keys are rejected, so `doctor` reports typos.

The web UI's **Rules** page keeps its rules in `~/.config/niriban/rules.toml`, in the same format. They
run after the rules in `config.toml`, so a config managed by Nix or home-manager can stay read-only.

## Files

| Path | Contents |
|---|---|
| `~/.config/niriban/config.toml` | configuration |
| `~/.config/niriban/rules.toml` | label rules from the web UI's Rules page |
| `~/.config/niriban/reminders.toml` | daily goal and reminders |
| `~/.local/share/niriban/reminders.json` | which reminders fired, so a restart doesn't repeat them |
| `~/.config/niriban/templates/*.toml` | ticket workspace templates |
| `~/.config/niriban/token` | extension bearer token (0600) |
| `~/.config/niriban/web-token` | web UI sign-in token (0600) |
| `~/.local/share/niriban/niriban.db` | event database (0600) |
| `$XDG_RUNTIME_DIR/niriban/ingest.sock` | private ingest socket (0600) |
| `$XDG_RUNTIME_DIR/niriban/state.sock` | live state stream (0600) |
| `/var/lib/niriban/ingest.sock` | shared ingest socket for agent users (optional) |
