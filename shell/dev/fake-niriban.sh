#!/bin/sh
# Stand-in for the niriban CLI in headless runs: a plausible `timeline -json`, and `track` calls logged.
if [ "$1" = track ]; then
  shift
  printf '%s\n' "$*" >> "$XDG_RUNTIME_DIR/track.log"
  exit 0
fi
exec node "$(dirname "$0")/fake-timeline.mjs"
