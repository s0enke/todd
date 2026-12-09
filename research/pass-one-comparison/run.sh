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
# wall time per side, compare.txt the comparison (compare.sh). A side that
# leaves a package without a result stops the run with its log's tail.
#
# Expected duration: several hours. The hook metrics' largest whole-package
# pass ones on the wrapper path, with a test selection, sum to about 5800 s
# (internal/lang/golang 1700 s, internal/mutation 1660 s, internal/runner
# 1560 s, passone 430 s, the rest 430 s). Here every package runs with all
# its tests and a cold build cache, so plan for 2-4 h on the old side and
# the helper side on top: start it when the host is idle for half a day.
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
pkgs=$(run php go list -f '{{if .GoFiles}}{{.ImportPath}}{{end}}' ./... | sed '/^$/d; s|^github.com/s0enke/todd$|.|; s|^github.com/s0enke/todd/||' | tr '\n' ' ')
echo "packages: $pkgs"
for side in old helper; do
	mode=; [ $side = helper ] && mode=helper
	start=$(date +%s)
	# GOCACHE in the container's /tmp: each side builds from a cold cache,
	# so the helper does not reuse the old side's builds.
	run -e TODD_PASS_ONE=$mode -e GOCACHE=/tmp/gocache -e CMP_ROOT=/w -e CMP_OUT=/w/$out/$side -e "CMP_PKGS=$pkgs" php \
		go test -count=1 -timeout 0 -v -run '^TestPassOneComparison$' ./internal/mutation/ > $out/$side.log 2>&1 || echo "$side: go test exit $?"
	echo "$side $(( $(date +%s) - start ))s" | tee -a $out/times.txt
	for p in $pkgs; do
		n=$(echo "$p" | tr / _); [ "$p" = . ] && n=root
		if [ ! -f "$out/$side/$n.json" ]; then
			echo "$side: no result for $p; the log's tail:"
			tail -30 "$out/$side.log"
			exit 1
		fi
	done
done
"$here/compare.sh" $out | tee $out/compare.txt
