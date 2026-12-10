#!/usr/bin/env bash
# Lock, kill the shell like a crash, start it again: the new shell must take the lock back.
# Runs against `dev/headless.sh start`; the compositor keeps the session locked once its locker dies.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hl() { "$here/headless.sh" "$@"; }
: "${HL:=${TMPDIR:-/tmp}/niriban-shell-headless}"
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: got $2, want $3"; fail=1; fi; }

hl qs ipc call shell lock
sleep 2
check "shell reports the lock" "$(hl qs ipc call shell lockState)" "secure"
kill -9 "$(cat "$HL/qs.pid")"
sleep 1
hl restart
sleep 3
check "restarted shell locks again" "$(hl qs ipc call shell lockState)" "secure"
exit $fail
