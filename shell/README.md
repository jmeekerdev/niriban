# niriban shell

A [Quickshell](https://quickshell.org) desktop shell for niri, sway and Hyprland, built around niriban's
live work tracking. It replaces a general-purpose shell such as Noctalia:

- **Bar** on every monitor. It shows:
  - that monitor's workspaces and its active window;
  - niriban's current context, task and a running timer, with a thin line showing
    progress toward your daily goal;
  - the tray, network, sound, battery, notifications, clock and power.
- **Sidebar** (click the niriban pill):
  - **Today**: what's being credited now, a goal ring, the day as a coloured
    strip, where the time went, tasks, recent work and time by user. **Track time**
    starts your own timer (say, a meeting on another device) or adds an earlier
    span, optionally as a new Jira ticket; click a recent row to relabel it or stop it counting.
    With Jira configured, a **Jira** card lists your tickets, searches the rest and files new
    ones; each ticket can open a workspace of its own or start a timer. A **Worklog** card
    reviews today's or yesterday's time per ticket and logs it to Jira.
  - **System**: Wi-Fi, Ethernet, do not disturb, stay awake, theme, lock, sliders,
    media, power profile, notification history and the calendar.
  - Drag a card by the grip on its top edge to reorder it; each tab keeps its order.
    The sidebar closes when the pointer moves to another monitor.
- **Calendar** (click the clock, or the sidebar's System tab): each day is shaded by its tracked
  time, up to a solid colour once the daily goal is met, with a dot for meetings. Point at a day for
  its total; click it for what it went to, and **Open day** for its timeline in the web UI.
- **Reminders**: a break nudge after long stretches, a nudge when you've worked
  a while with no task, and timed reminders (e.g. standup at 09:45 on weekdays).
  The daemon decides when they fire and keeps them, with the daily goal, in
  `~/.config/niriban/reminders.toml`, shared with the web UI. While the shell runs,
  the web UI leaves the notifications to it.
- **Lock screen** (ext-session-lock + PAM) on every monitor. Lock and suspend
  when idle, and lock before suspend (Settings → Session and displays). The lock sets logind's `LockedHint`, so niriban stops crediting
  as soon as you lock. The clock follows the 24-hour setting. The lock screen also
  shows the item that was paused, today's total against your goal, the next
  timed reminder and any waiting check-ins. Each can be turned off in
  Settings → Lock screen.
- **Power menu**: lock, suspend, log out, reboot, power off, restart shell.
  Destructive actions need a second press.
- **Launcher** with fuzzy search over apps and shell actions.
- **Notification server** with toasts and history, and a **polkit agent**. Either
  can be switched off in Settings → Session and displays, to keep another one.
- **Volume and brightness OSD**.
- **Prompts**: niriban's check-ins and away questions appear under the bar
  (hidden in Do Not Disturb); see [USAGE.md, Prompts](../USAGE.md#prompts).
- **Dock memory**: when a set of monitors returns, the shell restores monitor
  positions and puts workspaces and windows back where they were. See below.
- **Eight themes**: Nebula, Ember, Glacier, Verdant, Sakura and Graphite (dark),
  Paper and Daylight (light). Tests check their contrast against WCAG.

## Run it

With the flake's home-manager module:

```nix
services.niriban = {
  enable = true;
  shell.enable = true;   # adds the niriban-shell systemd user service and fonts (Inter, JetBrains Mono)
};
```

Turn off whatever it replaces, because two of each will fight: Noctalia (or another
bar), mako/dunst (notifications) and other polkit agents (or switch the shell's own off
in Settings), and any swaylock or hyprlock idle setup. The shell locks on idle itself (Settings → Session).

### NixOS without flakes

In `configuration.nix`, fetch a release tag and define the user services yourself:

```nix
{ pkgs, ... }:
let
  tag = "v0.11.1";   # a release tag from this repo
  nirisrc = builtins.fetchTarball {
    url = "https://github.com/jmeekerdev/niriban/archive/${tag}.tar.gz";
    sha256 = "...";  # nix-prefetch-url --unpack <the url above>
  };
  niriban = pkgs.callPackage "${nirisrc}/nix/package.nix" { };
  niriban-shell = pkgs.callPackage "${nirisrc}/nix/shell-package.nix" { inherit niriban; };
in {
  imports = [ "${nirisrc}/nix/nixos-module.nix" ];   # optional: the shared ingest directory

  environment.systemPackages = [ niriban niriban-shell ];
  fonts.packages = niriban-shell.fonts;              # Inter + JetBrains Mono

  # The daemon: the shell shows live status only while it runs.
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

  systemd.user.services.niriban-shell = {
    description = "niriban desktop shell";
    wantedBy = [ "graphical-session.target" ];
    partOf = [ "graphical-session.target" ];
    after = [ "graphical-session.target" ];
    serviceConfig = {
      ExecStart = "${niriban-shell}/bin/niriban-shell";
      Restart = "on-failure";
      RestartSec = 2;
    };
  };
}
```

- `systemd.user.services` applies to every user. On a shared machine, add
  `unitConfig.ConditionUser = "<you>";` so only your session starts it.
- Both services restart on a rebuild that changes the tag. Don't also keep a
  `~/.config/systemd/user/niriban.service` (as `niriban init` writes): it overrides
  the one above and stays on the version it was written for.
- The lock screen authenticates through the `login` PAM service, which NixOS has by default.
- To update, change `tag`, run `nix-prefetch-url --unpack` on the new URL, paste
  the hash into `sha256`, and rebuild. Without `sha256` the download is not pinned
  and Nix may reuse a cached copy for up to an hour.

### Other ways

Without home-manager: `nix run github:jmeekerdev/niriban#niriban-shell`, or from a
clone, `qs -p shell`. It needs `gdbus` (glib) and, for brightness,
`brightnessctl` on `PATH`.

It works with whichever compositor it finds, the way the daemon does: the one
`XDG_CURRENT_DESKTOP` names, else the first of `NIRI_SOCKET`, `SWAYSOCK` and
`HYPRLAND_INSTANCE_SIGNATURE` that is set. On sway and Hyprland everything works except
[dock memory](#dock-memory), which needs niri. On sway, the window title shows only on the
focused monitor, and the lock screen reads the keyboard layout through `swaymsg`.
On Hyprland it reads it through `hyprctl`. Both tools come with their compositors.

## Key bindings

Everything is reachable through `niriban-shell ipc call shell <function>`. For niri:

```kdl
binds {
    Mod+Space        { spawn "niriban-shell" "ipc" "call" "shell" "launcher"; }
    Mod+T            { spawn "niriban-shell" "ipc" "call" "shell" "today"; }
    Mod+N            { spawn "niriban-shell" "ipc" "call" "shell" "system"; }
    Mod+Escape       { spawn "niriban-shell" "ipc" "call" "shell" "power"; }
    Mod+L            { spawn "niriban-shell" "ipc" "call" "shell" "lock"; }
    Mod+Comma        { spawn "niriban-shell" "ipc" "call" "shell" "settings"; }
    Mod+Shift+T      { spawn "niriban-shell" "ipc" "call" "shell" "track"; }
    XF86AudioRaiseVolume  allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "volumeUp"; }
    XF86AudioLowerVolume  allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "volumeDown"; }
    XF86AudioMute         allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "mute"; }
    XF86AudioMicMute      allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "micMute"; }
    XF86MonBrightnessUp   allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "brightnessUp"; }
    XF86MonBrightnessDown allow-when-locked=true { spawn "niriban-shell" "ipc" "call" "shell" "brightnessDown"; }
}
```

On sway, the same calls go in `~/.config/sway/config`:

```
bindsym $mod+space exec niriban-shell ipc call shell launcher
bindsym $mod+t exec niriban-shell ipc call shell today
bindsym --locked XF86AudioRaiseVolume exec niriban-shell ipc call shell volumeUp
```

On Hyprland with a Lua config (0.57 and later):

```lua
hl.bind("SUPER + SPACE", hl.dsp.exec_cmd("niriban-shell ipc call shell launcher"))
hl.bind("SUPER + T", hl.dsp.exec_cmd("niriban-shell ipc call shell today"))
```

With a `hyprland.conf`: `bind = SUPER, SPACE, exec, niriban-shell ipc call shell launcher`.

Other functions: `drawer`, `popup network|audio|calendar` (a bar popup on the focused monitor), `lockState`, `trackStop`, `jiraOpen <KEY>`, `worklog` (the day's Jira worklogs, for review), `dnd`, `reload`, `closeAll`, `theme <Name>`,
`notify <summary> <body>`. `niriban-shell ipc show` lists them all.

`loginctl lock-session` also locks, and the shell locks before the system sleeps.

## Settings

Open them from the gear in the sidebar, by right-clicking the launcher orb, or with
`ipc call shell settings`. They are saved to `~/.config/niriban/shell.json`,
which you can also edit by hand; the shell reloads it as it changes. The keys are
listed in `services/Settings.qml`. The clock takes `timeFormat` and `dateFormat`
as Qt patterns (e.g. `"hh:mm"`, `"dddd d MMM"`) besides the presets in the panel;
`weekStart` is 0 for Sunday or 1 for Monday. `todayOrder` and `systemOrder` hold the sidebar's
card order (empty is the default); **Sidebar card order** in the panel resets both. `jiraProject` overrides `default_project` from
`config.toml` for tickets made in the shell. The daily goal and reminders in the panel
are saved by the daemon to `reminders.toml` (see [USAGE.md, Goal and reminders](../USAGE.md#goal-and-reminders)); the old
`dailyGoalHours` and reminder keys in `shell.json` are read once, to move them there.

## Dock memory

On niri only, the shell remembers, for each set of monitors (identified by make, model and
serial, so a dock that renumbers its ports still counts as the same set):

- each window's workspace;
- each workspace's monitor and order;
- which workspace was active on each monitor;
- each monitor's position, scale and rotation.

When monitors **appear** and the set matches one it has seen, it waits for niri to
finish its own shuffling, then moves back whatever niri didn't restore. Unplugging
never triggers a restore: niri gathers everything onto the remaining screen as usual.
Windows opened since the set was last seen are left alone. Reloading niri's config
forgets the remembered monitor positions, so the config wins. Memory is kept in
`~/.local/state/quickshell/…/placement.json`. Settings → Session and displays can
turn either part off or forget everything.

## Development

```sh
node --test tests/*.test.mjs        # logic: niri reducer, compositor model, dock planner, reminders, themes, …
dev/headless.sh start               # headless sway with 2 monitors, fake niri and niriban
WM=sway dev/headless.sh start       # the same, with the shell driving sway itself (no fake niri)
dev/headless.sh qs ipc call shell today
dev/headless.sh shot today          # screenshots to $OUT (default /tmp/niriban-shell-headless/shots)
dev/dock-test.sh                    # undock, move a window, redock on a new port: checks the restore
dev/hotplug-test.sh                 # swap every monitor repeatedly, locked and not: no crash, no stale screens
dev/lock-recovery-test.sh           # kill the shell while locked: the restarted shell locks again
dev/lock-race-test.sh               # the crashed shell still holds the lock: the restarted shell keeps asking
dev/headless.sh stop
```

`nix develop` provides sway, grim, quickshell and node.

Code is kept testable by putting logic in `lib/*.mjs`, plain JavaScript modules that
both Node and QML import. Qt's JavaScript engine lacks object spread, `??=`,
`Object.fromEntries` and a few other newer features; `tests/engine.test.mjs` fails if
`lib/` uses them. QML files hold layout and bindings only.

| Directory | Contents |
|---|---|
| `services/` | singletons: the compositor (`Wm`, with backends in `services/wm/`), Niri IPC, niriban state, network, audio, notifications, session, reminders, dock memory, theme, settings |
| `modules/` | bar, sidebar, lock screen, overlays (launcher, power menu, settings, OSD), notification toasts, wallpaper, polkit |
| `components/` | shared widgets: glass surfaces, icons, sliders, toggles, rings, cards |
| `lib/` | pure logic with tests in `tests/` |
| `dev/` | headless runner and fakes |
