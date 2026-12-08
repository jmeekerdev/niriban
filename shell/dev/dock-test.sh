#!/usr/bin/env bash
# End-to-end dock test against a running `dev/headless.sh start` session:
# undock, move a window, redock under a new connector name, and check the shell puts things back.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hl() { "$here/headless.sh" "$@"; }
win_ws() { hl niri '{"Fake":{"state":null}}' | node -e 'let d="";process.stdin.on("data",c=>d+=c).on("end",()=>{const s=JSON.parse(d).Ok;console.log(s.windows.find(w=>w.id==process.argv[1]).workspace_id)})' "$1"; }
ws_out() { hl niri '{"Fake":{"state":null}}' | node -e 'let d="";process.stdin.on("data",c=>d+=c).on("end",()=>{const s=JSON.parse(d).Ok;console.log(s.workspaces.find(w=>w.id==process.argv[1]).output)})' "$1"; }
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: got $2, want $3"; fail=1; fi; }

sleep 3   # let the shell record the docked layout
hl niri '{"Fake":{"clearLog":null}}' >/dev/null
hl niri '{"Fake":{"unplug":"HEADLESS-2"}}' >/dev/null
sleep 4
check "undock moves workspace 4 to the laptop" "$(ws_out 4)" "HEADLESS-1"
hl niri '{"Fake":{"moveWindow":{"id":14,"ws":1}}}' >/dev/null   # user drags a window while undocked
hl niri '{"Fake":{"touch":5}}' >/dev/null                        # niri will not send workspace 5 back by itself
sleep 3
hl niri '{"Fake":{"plug":{"name":"HEADLESS-2","as":"HEADLESS-3"}}}' >/dev/null
sleep 6
check "window 14 is back on workspace 4" "$(win_ws 14)" "4"
check "workspace 5 is back on the big monitor" "$(ws_out 5)" "HEADLESS-3"
check "workspace 4 is on the big monitor" "$(ws_out 4)" "HEADLESS-3"
check "window 11 stayed on the laptop" "$(win_ws 11)" "1"
echo "actions sent:"; cat "${HL:-${TMPDIR:-/tmp}/niriban-shell-headless}/niri-actions.log"
exit $fail
