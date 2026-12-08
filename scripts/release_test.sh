#!/usr/bin/env bash
# Exercises release.sh against a throwaway repo and bare remote.
set -euo pipefail
script="$(cd "$(dirname "$0")" && pwd)/release.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
release() { bash "$script" "$@"; }
fail() { echo "FAIL: $*" >&2; exit 1; }

export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.invalid
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.invalid
git init -q --bare -b main "$tmp/remote.git"
git init -q -b main "$tmp/repo" && cd "$tmp/repo"
git remote add origin "$tmp/remote.git"
echo 0.1.0 > VERSION && git add VERSION && git commit -qm init && git push -q -u origin main

[[ $(release --dry-run) == 0.1.1 ]] || fail "default bump is patch"
[[ $(release --dry-run minor) == 0.2.0 ]] || fail "minor bump"
[[ $(release --dry-run major) == 1.0.0 ]] || fail "major bump"
[[ $(release --dry-run 0.4.2) == 0.4.2 ]] || fail "explicit version"
release --dry-run 0.0.9 2>/dev/null && fail "accepted a lower version"
release --dry-run nope 2>/dev/null && fail "accepted a bad version"

echo dirty > f && git add f
release 2>/dev/null && fail "released a dirty tree"
git commit -qm work

release >/dev/null
[[ $(cat VERSION) == 0.1.1 ]] || fail "VERSION not bumped"
[[ $(git -C "$tmp/remote.git" rev-parse main) == $(git rev-parse HEAD) ]] || fail "main not pushed"
[[ $(git -C "$tmp/remote.git" rev-parse 'v0.1.1^{}') == $(git rev-parse HEAD) ]] || fail "tag not pushed"
echo "release tests passed"
