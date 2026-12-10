#!/usr/bin/env bash
# Replace every monitor over and over (like docking while asleep), locked and not, against a running
# `dev/headless.sh start`: the shell must survive and never touch a screen that is gone.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hl() { "$here/headless.sh" "$@"; }
: "${HL:=${TMPDIR:-/tmp}/niriban-shell-headless}"
export WAYLAND_DISPLAY=$(cat "$HL/wayland") SWAYSOCK=$(cat "$HL/swaysock")
names() { swaymsg -t get_outputs -r | node -e 'let d="";process.stdin.on("data",c=>d+=c).on("end",()=>JSON.parse(d).forEach(o=>console.log(o.name)))'; }
qspid=$(cat "$HL/qs.pid")
from=$(wc -l < "$HL/qs.log")

round() {
  local old new
  old=$(names)
  swaymsg create_output >/dev/null
  swaymsg create_output >/dev/null
  new=$(names | grep -vxF "$old" | node -e 'let d="";process.stdin.on("data",c=>d+=c).on("end",()=>console.log(JSON.stringify(d.trim().split("\n"))))')
  sleep "0.$((RANDOM % 3))"
  hl niri "{\"Fake\":{\"replace\":$new}}" >/dev/null
  for o in $old; do swaymsg output "$o" unplug >/dev/null; sleep "0.0$((RANDOM % 9))"; done
  sleep "0.$((RANDOM % 5))"
}

for pass in unlocked locked; do
  [ "$pass" = locked ] && { hl qs ipc call shell lock; sleep 2; }
  for _ in $(seq "${ROUNDS:-20}"); do
    round
    kill -0 "$qspid" 2>/dev/null || { echo "FAIL shell died ($pass)"; exit 1; }
  done
done
sleep 2
kill -0 "$qspid" 2>/dev/null || { echo "FAIL shell died"; exit 1; }
echo "ok   shell survived"
state=$(hl qs ipc call shell lockState)
[ "$state" = secure ] && echo "ok   still locked" || { echo "FAIL lock state $state"; exit 1; }
dangling=$(tail -n +"$from" "$HL/qs.log" | grep -c "dangling screen" || true)
[ "$dangling" = 0 ] && echo "ok   no dangling screens" || { echo "FAIL $dangling uses of dangling screens"; exit 1; }
