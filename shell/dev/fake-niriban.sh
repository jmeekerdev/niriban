#!/bin/sh
# Stand-in for `niriban timeline -json` with a plausible day, for headless screenshots.
exec node "$(dirname "$0")/fake-timeline.mjs"
