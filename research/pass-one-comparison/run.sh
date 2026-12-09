#!/bin/sh
# #1093: a full pass one over todd's packages on both paths, outside the
# guard. Run it while the guard host is otherwise idle.
#
# usage: research/pass-one-comparison/run.sh [worktree]   (default ../todd-1093)
#
# The worktree is made at origin/main if missing. driver_test.go.txt goes
# into its internal/mutation (untracked), then each side runs mutation.Set on
# every package in the php image: first TODD_PASS_ONE= (the wrapper), then
# TODD_PASS_ONE=helper. Results land in <worktree>/.pass-one-comparison/:
# old/ and helper/ hold <pkg>.json and <pkg>.metrics.jsonl, times.txt the
# wall time per side, compare.txt the comparison (compare.sh).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
wt=${1:-$here/../../../todd-1093}
if [ ! -d "$wt" ]; then
	git -C "$here" fetch -q origin main
	git -C "$here" worktree add -q --detach "$wt" origin/main
fi
wt=$(cd "$wt" && pwd)
cd "$wt"
echo "worktree $wt at $(git rev-parse --short HEAD)"
cp "$here/driver_test.go.txt" internal/mutation/zz_passonecompare_test.go
out=.pass-one-comparison
mkdir -p $out/old $out/helper
: > $out/times.txt
docker volume create todd-go >/dev/null
run() { docker compose -p todd-1093 run --build --quiet-build --rm -T -e GOFLAGS=-tags=php "$@"; }
pkgs=$(run php go list -f '{{if .GoFiles}}{{.ImportPath}}{{end}}' ./... | sed 's|^github.com/s0enke/todd/*||; s|^$|.|' | tr '\n' ' ')
echo "packages: $pkgs"
for side in old helper; do
	mode=; [ $side = helper ] && mode=helper
	start=$(date +%s)
	run -e TODD_PASS_ONE=$mode -e CMP_ROOT=/w -e CMP_OUT=/w/$out/$side -e "CMP_PKGS=$pkgs" php \
		go test -count=1 -timeout 0 -v -run '^TestPassOneComparison$' ./internal/mutation/ > $out/$side.log 2>&1 || echo "$side: go test exit $?"
	echo "$side $(( $(date +%s) - start ))s" | tee -a $out/times.txt
done
"$here/compare.sh" $out | tee $out/compare.txt
