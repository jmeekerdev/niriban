#!/usr/bin/env bash
# Run the shell in a headless sway with fake niri and niriban, for screenshots and checks.
# Needs sway, grim, qs (quickshell), node and dbus-run-session on PATH; never touches your session.
# WM=sway skips the fake niri, so the shell drives the headless sway itself.
#   dev/headless.sh start [scenario]   start sway (two monitors), fakes and the shell
#   dev/headless.sh shot NAME          screenshot every monitor to $OUT/NAME.png
#   dev/headless.sh qs ARGS...         run `qs` (e.g. `ipc call shell drawer`) against the shell
#   dev/headless.sh niri JSON          send a raw request to the fake niri
#   dev/headless.sh restart            start the shell again (after a test killed it)
#   dev/headless.sh stop
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
shell=$(dirname "$here")
: "${HL:=${TMPDIR:-/tmp}/niriban-shell-headless}"
: "${OUT:=$HL/shots}"
export NIRIBAN_SHELL_NOGRAB=1 NIRIBAN_SHELL_NOLOGIND=1  # NOLOGIND: never set the real session's LockedHint
export XDG_RUNTIME_DIR=$HL/run XDG_CONFIG_HOME=$HL/config XDG_STATE_HOME=$HL/state XDG_CACHE_HOME=$HL/cache
export WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER=${WLR_RENDERER:-pixman}
export NIRIBAN_BIN=$here/fake-niriban.sh
if [ "${WM:-niri}" = sway ]; then unset NIRI_SOCKET; else export NIRI_SOCKET=$HL/run/niri.sock; fi
mkdir -p "$HL/run" "$HL/config/niriban" "$OUT"
# Polkit lives on the real system bus: never let a test shell register as this user's agent.
node -e 'const fs=require("fs"),p=process.argv[1];let s={};try{s=JSON.parse(fs.readFileSync(p))}catch{};s.polkitAgent=false;fs.writeFileSync(p,JSON.stringify(s,null,2))' "$HL/config/niriban/shell.json"
chmod 700 "$HL/run"

launch() {
  ${SHELL_CMD:-qs -p "$shell"} >> "$HL/qs.log" 2>&1 &
  echo $! > "$HL/qs.pid"
}

session() {
  export WAYLAND_DISPLAY=$(cat "$HL/wayland") SWAYSOCK=$(cat "$HL/swaysock") DBUS_SESSION_BUS_ADDRESS=$(cat "$HL/bus")
}

# reap ends what the shell left behind (gdbus monitors, clients) by their sandbox XDG_RUNTIME_DIR, sparing this script's ancestors.
reap() {
  local keep=" " p=$$ e pid
  while [ "$p" -gt 1 ]; do keep+="$p "; p=$(awk '{print $4}' "/proc/$p/stat"); done
  for e in /proc/[0-9]*/environ; do
    pid=$(basename "$(dirname "$e")")
    [[ $keep == *" $pid "* ]] && continue
    grep -qzx "XDG_RUNTIME_DIR=$HL/run" "$e" 2>/dev/null && kill "$pid" 2>/dev/null
  done
  return 0
}

case "${1:-}" in
start)
  "$0" stop >/dev/null 2>&1 || true
  sleep 0.3
  rm -f "$HL"/run/wayland-* "$HL"/run/sway-ipc.* "$HL"/run/niriban-shell-locked
  echo 'output * bg #000000 solid_color' > "$HL/sway.conf"
  dbus-run-session ${DBUS_DAEMON:+--dbus-daemon=$DBUS_DAEMON} ${DBUS_CONFIG:+--config-file=$DBUS_CONFIG} -- \
    sh -c "echo \$DBUS_SESSION_BUS_ADDRESS > '$HL/bus'; exec sway -c '$HL/sway.conf'" > "$HL/sway.log" 2>&1 &
  for _ in $(seq 100); do ls "$HL"/run/sway-ipc.* >/dev/null 2>&1 && break; sleep 0.1; done
  ls "$HL"/run | grep -m1 '^wayland-[0-9]*$' > "$HL/wayland"
  ls "$HL"/run/sway-ipc.* | head -1 > "$HL/swaysock"
  session
  swaymsg create_output >/dev/null
  swaymsg output HEADLESS-1 mode 1920x1080 position 0 0 >/dev/null
  swaymsg output HEADLESS-2 mode 2560x1440 position 1920 0 >/dev/null
  if [ -n "${NIRI_SOCKET:-}" ]; then
    node "$here/fake-niri.mjs" "$NIRI_SOCKET" "$HL/niri-actions.log" > "$HL/niri.log" 2>&1 &
    echo $! > "$HL/niri.pid"
  fi
  node "$here/fake-state.mjs" "$HL/run/niriban/state.sock" "${2:-work}" > "$HL/state.log" 2>&1 &
  echo $! > "$HL/state.pid"
  sleep 0.3
  : > "$HL/qs.log"
  launch
  sleep "${WAIT:-4}"
  grep -E "ERROR|WARN.*(qml|Type|undefined|ReferenceError|TypeError)" "$HL/qs.log" | grep -v portal | head -20 || true
  ;;
shot)
  session
  grim "$OUT/$2.png"
  echo "$OUT/$2.png"
  ;;
restart) session; launch ;;
qs) shift; session; ${SHELL_CMD:-qs -p "$shell"} "$@" ;;
niri) shift; node -e 'const s=require("net").connect(process.argv[1],()=>s.write(process.argv[2]+"\n"));s.on("data",d=>{process.stdout.write(d);s.end()})' "$NIRI_SOCKET" "$1" ;;
stop)
  # Only processes this script started (pid files), so a real shell on the machine is never touched.
  for f in qs niri state; do [ -f "$HL/$f.pid" ] && kill "$(cat "$HL/$f.pid")" 2>/dev/null; rm -f "$HL/$f.pid"; done
  pkill -f "sway -c $HL/sway.conf" || true
  reap
  ;;
*) sed -n '2,9p' "$0"; exit 2 ;;
esac
