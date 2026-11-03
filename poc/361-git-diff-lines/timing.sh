#!/usr/bin/env bash
# Timing for #361 on a real project: the mutation run of package PKG with
# the uncommitted changes of REPO, three ways: the whole package, --match
# on FUNCS (todd today), and --git-diff-lines with the throwaway base repo.
# Each run is listed first (mutant count, --exec=true), then run with the
# tests (TIMED=1), as todd's pass 1 does.
#
# usage: timing.sh REPO PKG FUNCS   e.g. timing.sh ~/x/todd internal/check Check
# EXEC and COMPOSE as in run.sh.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
repo=$1 pkg=$2 funcs=$3
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
EXEC=${EXEC:-docker run --rm -i -v .:/w -v todd-go:/go -w /w -e GOCACHE=/go/cache -e GOTOOLCHAIN=auto golang:1.26-bookworm}
x() { $EXEC sh -c "$1
rc=\$?; rm -rf .git; exit \$rc"; }
eval "$(sed -n '/^mutago=/p; /^base=/,/^rm -rf .todd-base.$/p' "$here/run.sh")"
tool=${mutago% --exec=true}

shadow() {
  local s=$work/shadow
  rm -rf "$s" && mkdir -p "$s/.todd-base"
  (cd "$repo" && tar --exclude=.git -cf - .) | (cd "$s" && tar xf -)
  [ -z "${COMPOSE:-}" ] || cp "$COMPOSE" "$s/"
  (cd "$repo" && git diff --name-only HEAD) | while read -r f; do
    [ -e "$repo/$f" ] || continue
    mkdir -p "$s/.todd-base/$(dirname "$f")"
    (cd "$repo" && git show "HEAD:$f") > "$s/.todd-base/$f"
  done
  (cd "$repo" && git ls-files --others --exclude-standard) > "$s/.todd-base/.new"
  echo "$s"
}

count() { jq '[.killed[]?, .escaped[]?, .errored[]?] | length' "$1/report.json"; }

one() { # name, prelude, flags
  local s t0 t1
  s=$(shadow)
  (cd "$s" && x "$2$tool --exec=true $3 ./$pkg" > /dev/null 2>&1) || true
  printf '%-12s %4s mutants' "$1" "$(count "$s")"
  if [ -n "${TIMED:-}" ]; then
    s=$(shadow)
    t0=$(date +%s)
    (cd "$s" && x "$2$tool --timeout-coefficient=1.5 $3 ./$pkg" > "$work/$1.log" 2>&1) || true
    t1=$(date +%s)
    printf '  %5ss  %s' "$((t1 - t0))" "$(grep -o 'The mutation score is.*' "$work/$1.log" || tail -1 "$work/$1.log")"
  fi
  echo
}

one whole "" ""
one match "" "'--match=^($funcs)\$'"
one diff-lines "$base
" "--git-diff-lines --git-diff-base=HEAD"
