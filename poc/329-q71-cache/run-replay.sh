#!/bin/bash
# PoC for #329, part 2: replay the last N first-parent commits of main and
# compare keys. Exports each tree with git archive (on the host), then runs
# the replay where TODD_EXEC runs.
# Usage (repo root): poc/329-q71-cache/run-replay.sh <empty work dir> [N=31]
set -eu
work=$(mkdir -p "$1" && cd "$1" && pwd)
n=${2:-31}
poc=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$poc/../.." && pwd)
rm -rf "$work"/* && mkdir -p "$work/prog" "$work/trees"
cp "$poc/go.mod.txt" "$work/prog/go.mod" && cp "$poc/go.sum.txt" "$work/prog/go.sum" && mkdir "$work/prog/replay" && cp "$poc/replay/main.go.txt" "$work/prog/replay/main.go"
cp "$repo/compose.yaml" "$work/"
i=0
for c in $(git -C "$repo" rev-list --first-parent -n "$n" main | tac); do
  d="$work/trees/$(printf %02d $i)-$c"; mkdir "$d"
  git -C "$repo" archive "$c" | tar -x -C "$d"
  i=$((i+1))
done
cd "$work" && $TODD_EXEC sh -c 'cd prog && go build -o /tmp/replay ./replay && cd .. && /tmp/replay trees/*'
