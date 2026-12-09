#!/bin/sh
# Stand-in for the niriban CLI in headless runs: a plausible `timeline -json`, canned `jira` replies, calls logged.
if [ "$1" = track ]; then
  shift
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/track.log"
  exit 0
fi
if [ "$1" = jira ]; then
  shift
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/jira.log"
  case "$1" in
    status) echo '{"enabled":true,"default_project":"OPS"}' ;;
    mine) echo '[{"key":"OPS-12","summary":"Rotate the backup keys","status":"In Progress","assignee":"Me","url":"https://x/browse/OPS-12"},{"key":"OPS-31","summary":"Upgrade the build runners","status":"To Do","assignee":"Me","url":"https://x/browse/OPS-31"}]' ;;
    search) echo '[{"key":"WEB-7","summary":"Login page is slow","status":"To Do","assignee":"","url":"https://x/browse/WEB-7"}]' ;;
    create) echo '{"key":"OPS-99","summary":"new","status":"","assignee":"","url":"https://x/browse/OPS-99"}' ;;
  esac
  exit 0
fi
exec node "$(dirname "$0")/fake-timeline.mjs"
