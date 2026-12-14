#!/usr/bin/env bash
# A crashing shell lingers (dumping core) while its replacement starts: the compositor refuses the new lock
# until the old client is gone, so the new shell must keep trying. Runs against `dev/headless.sh start`.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hl() { "$here/headless.sh" "$@"; }
: "${HL:=${TMPDIR:-/tmp}/niriban-shell-headless}"
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: got $2, want $3"; fail=1; fi; }

hl qs ipc call shell lock
sleep 2
check "shell reports the lock" "$(hl qs ipc call shell lockState)" "secure"
old=$(cat "$HL/qs.pid")
kill -STOP "$old"
hl restart
sleep 3
kill -9 "$old"
kill -CONT "$old" 2>/dev/null || true
sleep 5
check "replacement locks once the old shell is gone" "$(hl qs ipc call shell lockState)" "secure"
exit $fail
