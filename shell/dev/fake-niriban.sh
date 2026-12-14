#!/bin/sh
# Stand-in for the niriban CLI in headless runs: a plausible `timeline -json`, canned `jira` replies, calls logged.
if [ "$1" = track ]; then
  shift
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/track.log"
  exit 0
fi
if [ "$1" = month ]; then
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/month.log"
  exec node "$(dirname "$0")/fake-month.mjs" "$3"
fi
if [ "$1" = nudge ] || [ "$1" = web ]; then
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/nudge.log"
  exit 0
fi
if [ "$1" = reminders ]; then
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/reminders.log"
  [ $# = 1 ] && echo '{"goal_hours":6,"break_after_min":90,"break_repeat_min":20,"away_reset_min":5,"no_task_after_min":45,"timed":[],"saved":false}'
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
if [ "$1" = worklog ]; then
  shift
  if [ "$1" = post ]; then
    cat >> "$XDG_RUNTIME_DIR/worklog.log"; echo >> "$XDG_RUNTIME_DIR/worklog.log"
    echo '[{"key":"OPS-12","action":"updated","id":"50"},{"key":"OPS-31","action":"created","id":"52"}]'
    exit 0
  fi
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/worklog.log"
  echo '{"date":"2026-12-08","unticketed_sec":4500,"step_sec":900,"entries":[
{"key":"OPS-12","summary":"Rotate the backup keys","started":"2026-12-08T09:05:00-06:00","measured_sec":8460,"seconds":8100,"comment":"Terminal: backups; Web: vault docs","logged":{"id":"50","seconds":3600,"comment":"Terminal: backups; Web: vault docs"}},
{"key":"OPS-31","summary":"Upgrade the build runners","started":"2026-12-08T13:10:00-06:00","measured_sec":2700,"seconds":2700,"comment":"Terminal: runners","other_sec":1800},
{"key":"WEB-7","summary":"Login page is slow","started":"2026-12-08T15:00:00-06:00","measured_sec":3600,"seconds":3600,"comment":"Web: profiler","logged":{"id":"51","seconds":3600,"comment":"Web: profiler"}},
{"key":"OPS-40","started":"2026-12-08T16:00:00-06:00","measured_sec":240,"seconds":0,"comment":""}]}'
  exit 0
fi
exec node "$(dirname "$0")/fake-timeline.mjs"
