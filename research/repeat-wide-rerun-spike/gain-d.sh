#!/bin/sh
# SPIKE #1633 gain run, part D (in the container): variant r3 (the gate).
#   A. the stretch c2..c6 in mode r3 from the snapshot after check 1; the
#      cache after c5 (the green) is kept as /s/gain/cache-snap5.
#   B. a narrow production edit after the green, three times each in off,
#      r3 and r3s, in turn, each from cache-snap5 and the tree after c5.
# The literals differ by run, so no run finds another's builds in Go's cache.
. /s/gain-lib.sh
(cd /s/todd && go build -o /s/gain/todd ./cmd/todd) || exit 2
rm -rf /s/gain/cache && cp -a /s/gain/cache-snap /s/gain/cache
git -C $P checkout -q -- . && git -C $P clean -fdq
echo "== mode r3 (N=${TODD_SPIKE_N:-50})" | tee -a /s/gain/steps.log
method "bu" | step "c2-r3" r3 $TOY
newtest "cu" | step "c3-r3" r3 $MAN
method "xu" | step "c4-r3" r3 $TOY
method "cu" | step "c5-r3" r3 $TOY
rm -rf /s/gain/cache-snap5 && cp -a /s/gain/cache /s/gain/cache-snap5
git -C $P status --short > /s/gain/status-r3-c5
find /s/gain/cache -name '*.json' -exec ls -l {} + > /s/gain/cache-files-r3-c5
method "cu" | sed 's/return "cu"/return "du"/' | step "c6-r3" r3 $TOY
find /s/gain/cache -name '*.json' -exec ls -l {} + > /s/gain/cache-files-r3
echo "== narrow checks from the snapshot after c5" | tee -a /s/gain/steps.log
for i in 1 2 3; do
	for m in off r3 r3s; do
		rm -rf /s/gain/cache && cp -a /s/gain/cache-snap5 /s/gain/cache
		method "cu" | sed "s/return \"cu\"/return \"e$i$m\"/" | step "n$i-$m" $m $TOY
	done
done
git -C $P status --short > /s/gain/status-r3
chown -R 1000:1000 /s/gain
