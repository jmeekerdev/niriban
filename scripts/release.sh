#!/usr/bin/env bash
# Bump VERSION, commit, tag vX.Y.Z and push main with the tag in one atomic push.
# Usage: release.sh [--dry-run] [patch|minor|major|X.Y.Z]   (default: patch)
set -euo pipefail
die() { echo "release: $*" >&2; exit 1; }

dry=0
[[ ${1:-} == --dry-run ]] && { dry=1; shift; }
level=${1:-patch}

cur=$(<VERSION)
[[ $cur =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || die "VERSION is not X.Y.Z: $cur"
ma=${BASH_REMATCH[1]} mi=${BASH_REMATCH[2]} pa=${BASH_REMATCH[3]}
case $level in
  patch) next="$ma.$mi.$((pa + 1))" ;;
  minor) next="$ma.$((mi + 1)).0" ;;
  major) next="$((ma + 1)).0.0" ;;
  *)
    [[ $level =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "not a version or level: $level"
    [[ $(printf '%s\n%s\n' "$cur" "$level" | sort -V | tail -1) == "$level" && $level != "$cur" ]] \
      || die "$level is not newer than $cur"
    next=$level ;;
esac
(( dry )) && { echo "$next"; exit 0; }

[[ $(git branch --show-current) == main ]] || die "not on main"
[[ -z $(git status --porcelain) ]] || die "working tree is not clean"
git fetch -q origin
[[ -z $(git rev-list HEAD..origin/main) ]] || die "origin/main has commits you don't; pull first"
git rev-parse -q --verify "refs/tags/v$next" >/dev/null && die "tag v$next already exists"

echo "$next" > VERSION
git commit -q -m "Release v$next" VERSION
git tag -a "v$next" -m "niriban $next"
git push -q --atomic origin main "v$next"
echo "released v$next"
