#!/bin/bash
# PoC for #329, part 3. Usage (repo root): $TODD_EXEC bash poc/329-q71-cache/gocache/run.sh
set -u
bash "$(dirname "$0")/../build.sh" && cp /tmp/poc329/bin/gocache /tmp/gocache || exit 1
c=/tmp/outcomes
rm -rf $c
echo "1. 120 mutants, 100ms each, killed after 0.5s (SIGKILL):"
timeout -s KILL 0.5 /tmp/gocache mutants $c 120 100; echo "   exit $? (137 = killed)"
echo "2. the same check again, then once more:"
/tmp/gocache mutants $c 120 100
/tmp/gocache mutants $c 120 100
echo "3. two checks at once on a fresh cache, 500 mutants each, 1ms:"
rm -rf $c
/tmp/gocache mutants $c 500 1 & /tmp/gocache mutants $c 500 1 & wait
/tmp/gocache mutants $c 500 1
echo "4. two-phase lookup across tree versions:"
/tmp/gocache twophase /tmp/twophase
echo "5. a damaged entry:"
/tmp/gocache damage /tmp/damage
