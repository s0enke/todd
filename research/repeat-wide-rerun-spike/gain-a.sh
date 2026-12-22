#!/bin/sh
# SPIKE #1633 gain run, part A (in the container): a fresh project clone, the
# last green (HEAD's map, built by the first check), then check 1, the wide
# edit. Leaves the cache as /s/gain/cache-snap for part B.
rm -rf /s/gain && mkdir -p /s/gain
. /s/gain-lib.sh
(cd /s/todd && go build -o /s/gain/todd ./cmd/todd) || exit 2
git clone -q /s/todd-base $P || exit 2
git -C $P log -1 --format=%H | tee /s/gain/commit

# c0: builds HEAD's map (the last green). A narrow edit that breaks a test.
git -C $P show HEAD:$TOY | sed 's/return "toy.mod"/return "toy.modx"/' | step c0 "" $TOY
# c1: the wide edit: a new method on Toy.
method a | step c1 "" $TOY
git -C $P status --short | tee /s/gain/status-after-c1
rm -rf /s/gain/cache-snap && cp -a /s/gain/cache /s/gain/cache-snap
du -sh /s/gain/cache | tee /s/gain/cache-size
find /s/gain/cache -name '*.json' -size +100k -exec ls -l {} + | tee /s/gain/cache-files
chown -R 1000:1000 /s/gain
