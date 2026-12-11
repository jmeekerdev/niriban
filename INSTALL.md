# Installing niriban

niriban has these parts:

| Part | Runs as | Purpose |
|---|---|---|
| `niriban daemon` | you, as a systemd user service | records events into `~/.local/share/niriban/niriban.db` |
| shell + Claude Code hooks | you, and optionally a sandboxed agent user | send command and session events with `niriban emit` |
| browser extension | your browser | sends active-tab, focus, audio, mic/camera-in-use and interaction metadata |
| `niriban-shell` (optional) | you, as a systemd user service | Quickshell desktop shell: bar, sidebar, lock screen, notifications ([shell/README.md](shell/README.md)) |

The daemon also serves the web UI (board, day editor, week report, rule and template editors) on
`127.0.0.1:47321`; `niriban web -open` signs you in.

Requirements: Linux, one of [niri](https://github.com/YaLTeR/niri) (developed against 26.04),
[sway](https://swaywm.org) (1.10 or later) or [Hyprland](https://hypr.land) (tested with 0.57), and a
Chromium-based browser for the extension. niriban finds the running compositor by itself; set
`compositor` in config.toml to choose one ([USAGE.md](USAGE.md#configuration)).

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
# optional: written to ~/.config/niriban/config.toml (see USAGE.md, Configuration)
# services.niriban.settings = { idle_timeout = "3m"; };
# optional: the desktop shell (see shell/README.md)
# services.niriban.shell.enable = true;
```

This installs `niriban`, a `niriban.service` user unit tied to
`graphical-session.target`, and shell hooks for every shell home-manager
manages (`programs.bash`, `programs.zsh`, `programs.fish`); set `shellHooks = false` to add them
yourself. `package` overrides the niriban package.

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
  tag = "v0.11.1";   # a release tag from this repo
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
For the desktop shell as well, see [shell/README.md](shell/README.md).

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

The daemon needs the compositor's socket and `WAYLAND_DISPLAY` in the systemd user
environment (the compositor's socket for windows, the Wayland socket for idle):

| Compositor | Variables | Usually imported by |
|---|---|---|
| niri | `NIRI_SOCKET WAYLAND_DISPLAY` | `niri-session` |
| sway | `SWAYSOCK WAYLAND_DISPLAY XDG_CURRENT_DESKTOP` | your sway config, see below |
| Hyprland | `HYPRLAND_INSTANCE_SIGNATURE WAYLAND_DISPLAY XDG_CURRENT_DESKTOP` | `uwsm`, or your Hyprland config |

If your session doesn't import them, do it from the compositor's startup, for example in sway:
`exec systemctl --user import-environment SWAYSOCK WAYLAND_DISPLAY XDG_CURRENT_DESKTOP`.

Without systemd, start `niriban daemon` from the compositor's config instead
(niri: `spawn-at-startup "niriban" "daemon"`; sway: `exec niriban daemon`; Hyprland: `exec-once`).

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

## Verify

```sh
niriban doctor            # every component; FAIL lines need attention
niriban events --since 10m
niriban today             # where today's time went, by context and task (-date YYYY-MM-DD|yesterday)
niriban timeline          # the same as ordered segments; runs shorter than -brief (1m) fold together
```

`doctor` checks the compositor (which one, and its version), the idle source, Jira (when configured), workspace templates, the
reminders file, PipeWire, logind (lock and suspend), the daemon socket, the extension endpoint and token,
and the shared socket. It also shows when each source (wm, idle, shell, browser, claude) last reported,
per user.

Next: [USAGE.md](USAGE.md) covers reports, corrections, Jira, the web UI, reminders, prompts and
every configuration key.

---

## Troubleshooting

- **`compositor: no supported compositor found`**: the user service didn't inherit the
  compositor's environment. See the `import-environment` table in section B, step 3.
  With `compositor` set in config.toml, the message names the one variable that is missing.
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
