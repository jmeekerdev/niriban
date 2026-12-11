# Installing niriban

niriban has three parts:

| Part | Runs as | Purpose |
|---|---|---|
| `niriban daemon` | you, as a systemd user service | records events into `~/.local/share/niriban/niriban.db` |
| shell + Claude Code hooks | you, and optionally a sandboxed agent user | send command and session events with `niriban emit` |
| browser extension | your browser | sends active-tab, focus, audio, mic/camera-in-use and interaction metadata |

Requirements: Linux, the [Niri](https://github.com/YaLTeR/niri) compositor
(developed against 26.04), and a Chromium-based browser for the extension.

Idle detection is built in: niriban asks the compositor directly
(`ext_idle_notifier_v1` version 2, "input idle"), so it works alongside any
shell or idle daemon, and it ignores idle inhibitors such as video playback or
a "keep awake" toggle. `swayidle` is only needed as a fallback on compositors
without that protocol.

Choose **A (NixOS / home-manager)**, **A2 (NixOS without flakes)** or **B (any distro)**, then continue with
**Browser extension** and **Verify**.

---

## A. NixOS with flakes

### 1. Add the input

```nix
# flake.nix of your system configuration
inputs.niriban.url = "github:jmeekerdev/niriban";
# or pin a release: "github:jmeekerdev/niriban/v0.1.0"
```

### 2. System module (only needed for a sandboxed agent user)

If you run Claude Code (or other tools) as a separate Unix user, that user
sends events through a group-writable socket in `/var/lib/niriban`. The NixOS
module creates the `niriban` group and that directory:

```nix
# nixosConfigurations.<host>.modules
niriban.nixosModules.default
{
  services.niriban = {
    enable = true;
    owner = "alice";             # the user who runs the daemon
    agentUsers = [ "claude" ];   # users allowed to send shell/claude events
  };
}
```

Skip this step if everything runs as one user.

### 3. home-manager module

For the user who runs the daemon:

```nix
# home-manager configuration for alice
imports = [ inputs.niriban.homeManagerModules.default ];
services.niriban.enable = true;
# optional: written to ~/.config/niriban/config.toml (see Configuration)
# services.niriban.settings = { idle_timeout = "3m"; };
```

This installs `niriban`, a `niriban.service` user unit tied to
`graphical-session.target`, and shell hooks for every shell home-manager
manages (`programs.bash`, `programs.zsh`, `programs.fish`).

For the agent user (hooks only, no daemon):

```nix
imports = [ inputs.niriban.homeManagerModules.default ];
services.niriban = { enable = true; daemon = false; };
```

If the agent user has no home-manager, add
`inputs.niriban.packages.${system}.default` to `environment.systemPackages`
and set up its hooks by hand (see **Shell hooks** in section B).

Rebuild, then log out and back in so the user service starts with the graphical session.

### 4. Claude Code hooks

As each user who runs Claude Code, merge the `hooks` from
`niriban shell-init claude` into `~/.claude/settings.json`. The hook
prints nothing and always exits 0, so it never affects Claude.

---

## A2. NixOS without flakes

In `configuration.nix` (or a file it imports), fetch a release tag and define the
user service yourself:

```nix
{ pkgs, ... }:
let
  tag = "v0.9.0";   # a release tag from this repo
  nirisrc = builtins.fetchTarball {
    url = "https://github.com/jmeekerdev/niriban/archive/${tag}.tar.gz";
    sha256 = "...";  # nix-prefetch-url --unpack <the url above>
  };
  niriban = pkgs.callPackage "${nirisrc}/nix/package.nix" { };
in {
  imports = [ "${nirisrc}/nix/nixos-module.nix" ];   # optional: the shared directory (A.2)

  environment.systemPackages = [ niriban ];

  systemd.user.services.niriban = {
    description = "niriban work tracker";
    wantedBy = [ "graphical-session.target" ];
    partOf = [ "graphical-session.target" ];
    after = [ "graphical-session.target" ];
    serviceConfig = {
      ExecStart = "${niriban}/bin/niriban daemon";
      Restart = "on-failure";
      RestartSec = 5;
    };
  };
}
```

`systemd.user.services` applies to every user; on a shared machine add
`unitConfig.ConditionUser = "<you>";`. Rebuild, then run `niriban init --no-systemd` once
for the config file and extension token, and add the shell hooks from **B.4** by hand.
For the desktop shell as well, see `shell/README.md`.

---

## B. Any distro (static binary)

### 1. Prerequisites

| Need | Arch | Debian / Ubuntu | Fedora |
|---|---|---|---|
| Go 1.26 or newer (build only) | `pacman -S go` | `apt install golang-go` | `dnf install golang` |
| git (to get the extension) | `pacman -S git` | `apt install git` | `dnf install git` |
| swayidle (only for compositors without input idle) | `pacman -S swayidle` | `apt install swayidle` | `dnf install swayidle` |

If your distro's Go is older than 1.26 but at least 1.21, the `go` command
downloads the right toolchain by itself (`GOTOOLCHAIN=auto`, the default).
Otherwise install Go from <https://go.dev/dl/>.

Make sure `~/.local/bin` (or `~/go/bin` for `go install`) is on your `PATH`.

### 2. Install the binary

Pick one:

```sh
# a) go install: puts niriban in ~/go/bin (or $GOBIN)
CGO_ENABLED=0 go install github.com/jmeekerdev/niriban/cmd/niriban@latest

# b) from a clone: the clone is also what you load the browser extension from
git clone https://github.com/jmeekerdev/niriban.git ~/src/niriban
cd ~/src/niriban
CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o ~/.local/bin/niriban ./cmd/niriban

# c) copy a binary built elsewhere: it's statically linked and has no runtime dependencies
scp otherhost:.local/bin/niriban ~/.local/bin/
```

Check it with `niriban version`.

If an agent user also needs the binary, install a copy system-wide so its
hooks can find `niriban` on its `PATH`:

```sh
sudo install -m 755 "$(command -v niriban)" /usr/local/bin/niriban
```

### 3. Initialise

```sh
niriban init
```

This writes `~/.config/niriban/config.toml`, creates the extension token at
`~/.config/niriban/token` (mode 0600), and installs
`~/.config/systemd/user/niriban.service`. It then prints the remaining steps.
The unit runs the binary at the path `init` was run from; if you move or reinstall
the binary elsewhere, run `niriban init` again. On NixOS use `--no-systemd`: the path
would be a Nix store path that later rebuilds leave behind (see **A** or **A2**).

```sh
systemctl --user daemon-reload
systemctl --user enable --now niriban
```

The daemon needs `NIRI_SOCKET` and `WAYLAND_DISPLAY` in the systemd user
environment (Niri's socket for windows, the Wayland socket for idle). Starting Niri with `niri-session` imports them. Otherwise run
`systemctl --user import-environment NIRI_SOCKET WAYLAND_DISPLAY` from your
Niri startup.

Without systemd, start `niriban daemon` from your Niri config
(`spawn-at-startup "niriban" "daemon"`).

### 4. Shell hooks

Add the hook for each shell you use, as your user and as the agent user:

```sh
# ~/.bashrc
eval "$(niriban shell-init bash)"
# ~/.zshrc
eval "$(niriban shell-init zsh)"
# ~/.config/fish/config.fish
niriban shell-init fish | source
```

Commands that start with a space are not recorded. In bash this needs
`HISTCONTROL=ignorespace`, or `ignoreboth`; the hook then handles hiding itself
(it changes `HISTCONTROL` to drop `ignorespace` and deletes those commands from
history), so a repeated command under `ignoredups` is still recorded.

### 5. Claude Code hooks

Same as section A, step 4: merge the output of `niriban shell-init claude`
into `~/.claude/settings.json`.

### 6. Shared socket for an agent user (optional)

Run once, as root:

```sh
groupadd -f niriban
usermod -aG niriban claude                     # the agent user
install -d -m 2710 -o alice -g niriban /var/lib/niriban
install -d -m 2750 -o alice -g niriban /var/lib/niriban/outbox
systemctl --user restart niriban               # as alice
```

The agent user can then send `shell` and `claude` events, and nothing else.
It can't read the database, and the socket never replies.

---

## Browser extension

The extension isn't published in a store. Load it unpacked from a clone of
this repository. Keep the clone at a stable path, because the browser
remembers the extension by that path.

1. Open `brave://extensions` (or `chrome://extensions`) and turn on
   **Developer mode**.
2. Click **Load unpacked** and choose the repository's `extension/` folder.
3. Open the extension's **Details → Extension options**.
4. Paste the contents of `~/.config/niriban/token`, leave the port at
   `47321` unless you changed `http_addr`, and click **Save** and then **Test connection**.
5. Optionally, list domains that must never be reported (one per line;
   subdomains are included).

The extension sends only origin + path, never query strings, fragments or
page contents. Incognito tabs are never reported.

On meeting sites (Teams, Slack, Google Meet, Zoom's web client) it also reports
whether the tab currently holds a microphone or camera, as a plain yes/no,
which marks a call even when nobody else is talking. Reload any meeting tab
that was already open when you installed or updated the extension.

The daemon also watches PipeWire (through `pw-dump`) for apps recording from a
mic or camera. A browser recording while a meeting-site tab is open counts as a
call from its first second. This works even when a site opens the mic in a way
the extension can't see, as Teams sometimes does. With several meeting tabs
open, the call is the one that has played the most sound since the recording
started, so a Slack tab that sits open all day doesn't take over a Teams call.
A Slack call is labeled "Meeting: Slack huddle: <conversation>", read from the
huddle's popup window ("Meeting: Slack huddle" until the popup has a title); the
main Slack tab's title shows the channel you're reading, not the huddle's. If you set
`meeting_url_patterns` yourself, add `'^https://app\.slack\.com/'` to it.

---

## Upgrading

- **NixOS:** `nix flake update niriban` in your configuration, then rebuild. If
  you pinned a release, change the tag first. Every push to `main` is a tagged
  release, listed under the repo's tags.
- **NixOS without flakes:** change `tag`, put the new `nix-prefetch-url --unpack` hash
  in `sha256`, and rebuild. The services restart by themselves.
- **go install:** run the same `go install …@latest` again.
- **From a clone:** `git pull`, rebuild with the same `go build` command, then
  reload the extension from `brave://extensions` if `extension/` changed.

Then restart the daemon with `systemctl --user restart niriban`. If you copied
the binary to `/usr/local/bin` for an agent user, copy it again.
The database is migrated automatically on start.

---

## Releasing

Each push to `main` is a release. Commit your work, then:

```sh
scripts/release.sh            # 0.1.0 -> 0.1.1; or: minor, major, or an explicit X.Y.Z
```

It bumps `VERSION`, commits, tags `vX.Y.Z` and pushes `main` and the tag together.
It refuses a dirty tree, a branch other than `main`, or a `main` behind `origin`.
`niriban version` and the Nix packages report the version from `VERSION`.

---

## Verify

```sh
niriban doctor            # every component; FAIL lines need attention
niriban events --since 10m
niriban today             # where today's time went, by context and task (-date YYYY-MM-DD|yesterday)
niriban timeline          # the same as ordered segments; runs shorter than -brief (1m) fold together
```

### Correcting time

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

Labels ending in `?` are low confidence. For example, the browser window's title
did not match a reported tab, or a meeting was detected only from audio.
Work in another user's windows or shells, such as the agent user, is labelled with that
user's name, e.g. `Claude Code: infra (ai)`. When such time exists, `today` adds a "By user"
section. Times count focused time only; an agent working in the background is not credited.

### Jira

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
niriban jira close OPS-12              # unname it; Niri removes it once its windows are gone
```

Niri keeps a named workspace even when it's empty. So when the last window on a ticket's
workspace closes (or moves away), the daemon removes the name, and Niri drops the workspace
once you leave it. A new ticket workspace is left alone until its first window opens. Only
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

#### Workspace templates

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

#### Worklogs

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

### Web UI: board and day editor

The daemon serves a web UI on the same loopback address as the extension endpoint
(`http_addr`, default `127.0.0.1:47321`). It is behind its own token in
`~/.config/niriban/web-token`, so it is readable only by your user:

```sh
niriban web          # prints the sign-in link
niriban web -open    # opens it in the default browser
```

The link sets a cookie that lasts a year. For an app window, open the link in Brave and install the
page as an app: use the install button at the right end of the address bar.
After that the app opens straight to the board. If the cookie is ever cleared, open the link again.

- **Board:** has four columns.
  - Backlog: your open Jira tickets plus items you add.
  - Today, In progress and Done.
  - Drag cards between columns, or use their buttons.
  - Starting a ticket opens its workspace, as `niriban jira open` does. Starting an ad-hoc item starts a timer on it.
  - A planned card moves to In progress by itself once it has time today.
  - Unfinished cards carry over to the next day and show how many days they have been carried.
  - Marking a ticket's card Done also moves the ticket to Done in Jira. It uses the transition to the status
    named Done, or else the first one to a Done-category status. If Jira refuses, for example when the workflow
    needs an In Review step first, the card is still done locally and the board shows why. Set
    `finish_on_done = false` under `[jira]` to keep Done local. Reopening a card doesn't touch Jira.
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

### Goal and reminders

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

### Prompts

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

### Live state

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

`doctor` checks the Niri socket, the idle source, logind (lock and suspend), the daemon socket, the extension
endpoint and token, the shared socket and the database. It also shows when
each source (niri, idle, shell, browser, claude) last reported, per user.

---

## Configuration

`~/.config/niriban/config.toml`. Every key is optional; these are the defaults:

```toml
http_addr            = "127.0.0.1:47321"   # extension endpoint and web UI; must be a loopback address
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

## Troubleshooting

- **`niri: NIRI_SOCKET is not set`**: the user service didn't inherit Niri's
  environment. See the `import-environment` note in section B, step 3.
- **`idle: using swayidle`** (warning): your compositor lacks input-idle
  support, so niriban fell back to swayidle. Idle inhibitors (video, keep-awake
  toggles) will then hide time away from the keyboard.
- **`idle: ... not found in PATH`**: the compositor lacks input idle and swayidle
  isn't installed. Install swayidle, or set `idle_source = "none"`.
- **`pipewire: pw-dump not found`** (warning): install PipeWire's tools
  (`pipewire` on most distros; the Nix package finds it itself). Until then,
  calls are detected only from sound and the browser extension.
- **`logind: lock and suspend will not be recorded`** (warning): the daemon
  can't reach systemd-logind (or elogind) on the system bus, or you have no
  graphical session. Away time from suspend is then inferred from gaps instead.
  Lock events also need a screen locker that reports the lock to logind
  (`LockedHint`). niriban-shell's lock screen does. With other lockers that
  don't, locks show up only as idle time.
- **`extension endpoint: connection refused`**: the daemon isn't running,
  or another program holds the port. Change `http_addr` and the port in the
  extension options to match.
- **`shared socket ... chown`**: `/var/lib/niriban` must be setgid (mode
  `2710`) or the daemon's user must be in the `niriban` group.
- **No events from the agent user**: check that it's in the `niriban` group
  (`id claude`). Then try
  `NIRIBAN_DEBUG=1 niriban emit idle end` as that user, which prints the error.

## Uninstall

```sh
systemctl --user disable --now niriban
rm -rf ~/.config/niriban ~/.local/share/niriban ~/.config/systemd/user/niriban.service
```

Then remove the shell and Claude hooks, the extension, and `/var/lib/niriban`
and the `niriban` group if you created them.
