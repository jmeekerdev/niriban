#!/usr/bin/env bash
# Run the compositor backends' live tests against real compositors, isolated from your session:
# a headless sway, and niri and Hyprland each nested in a headless mutter. Run inside `nix develop .#live`.
#   scripts/wm-live-test.sh [sway|niri|hyprland]...   (default: all three)
set -euo pipefail
cd "$(dirname "$0")/.."
# Unix socket paths are short-lived and short: Hyprland's must fit in 108 bytes.
HL=$(mktemp -d /tmp/nbwm.XXXX)
# Compositors fork and detach (Hyprland ignores SIGTERM while its parent goes), so cleanup finds
# every process by the sandbox runtime dir in its environment.
bg() { "$@" & }
reap() {
  local e
  for e in /proc/[0-9]*/environ; do
    grep -qzx "XDG_RUNTIME_DIR=$HL/run" "$e" 2>/dev/null && kill -"$1" "$(basename "$(dirname "$e")")" 2>/dev/null
  done
  return 0
}
trap 'reap TERM; sleep 0.5; reap KILL; rm -rf "$HL"' EXIT
mkdir -m 700 "$HL/run"
# Nothing from the live session may leak in: every client must find only the sandbox.
unset WAYLAND_DISPLAY DISPLAY SWAYSOCK I3SOCK NIRI_SOCKET HYPRLAND_INSTANCE_SIGNATURE XDG_CURRENT_DESKTOP
export HOME=$HL XDG_RUNTIME_DIR=$HL/run XDG_CONFIG_HOME=$HL/config XDG_CACHE_HOME=$HL/cache XDG_DATA_HOME=$HL/data XDG_STATE_HOME=$HL/state

# first prints the first path matching a glob; waitsock waits for one to appear.
first() { local f; for f in $1; do [ -e "$f" ] && { echo "$f"; return 0; }; done; return 1; }
waitsock() { for _ in $(seq 100); do first "$1" >/dev/null && return; sleep 0.1; done; echo "no $1" >&2; return 1; }

live_sway() {
  printf 'output * bg #000000 solid_color\n' > "$HL/sway.conf"
  WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=pixman bg sway -c "$HL/sway.conf" > "$HL/sway.log" 2>&1
  waitsock "$HL/run/sway-ipc.*"
  SWAYSOCK=$(first "$HL/run/sway-ipc.*") go test -count=1 -tags live -run TestLive -v ./internal/wm/sway/ \
    || { tail -n 20 "$HL/sway.log"; return 1; }
}

# host starts a headless mutter to nest a GL compositor in; it offers the protocol versions Hyprland needs.
host() {
  [ -e "$HL/run/wayland-host" ] && return
  export __EGL_VENDOR_LIBRARY_FILENAMES=$NIRIBAN_MESA/share/glvnd/egl_vendor.d/50_mesa.json
  export GBM_BACKENDS_PATH=$NIRIBAN_MESA/lib/gbm LIBGL_DRIVERS_PATH=$NIRIBAN_MESA/lib/dri
  bg dbus-run-session --config-file="$NIRIBAN_DBUS/share/dbus-1/session.conf" -- \
    mutter --headless --wayland --no-x11 --virtual-monitor 1280x800 --wayland-display=wayland-host > "$HL/mutter.log" 2>&1
  waitsock "$HL/run/wayland-host"
}

live_niri() {
  host
  printf 'spawn-at-startup "true"\n' > "$HL/niri.kdl"
  WAYLAND_DISPLAY=wayland-host bg niri -c "$HL/niri.kdl" > "$HL/niri.log" 2>&1
  waitsock "$HL/run/niri.*.sock"
  NIRI_SOCKET=$(first "$HL/run/niri.*.sock") go test -count=1 -tags live -run TestLive -v ./internal/wm/niri/ \
    || { tail -n 20 "$HL/niri.log"; return 1; }
}

live_hyprland() {
  host
  printf 'misc {\n  disable_hyprland_logo = true\n}\n' > "$HL/hyprland.conf"
  WAYLAND_DISPLAY=wayland-host bg Hyprland -c "$HL/hyprland.conf" > "$HL/hyprland.log" 2>&1
  waitsock "$HL/run/hypr/*/.socket2.sock"
  sig=$(basename "$(dirname "$(first "$HL/run/hypr/*/.socket2.sock")")")
  HYPRLAND_INSTANCE_SIGNATURE=$sig go test -count=1 -tags live -run TestLive -v ./internal/wm/hyprland/ \
    || { tail -n 20 "$HL/hyprland.log" "$HL/mutter.log"; return 1; }
}

for wm in "${@:-sway niri hyprland}"; do
  for w in $wm; do "live_$w"; done
done
