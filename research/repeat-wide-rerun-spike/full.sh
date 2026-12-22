#!/bin/sh
# SPIKE #1633. In the container: apply the prototype to /s/todd, then the
# full suite in CI's form with JSON events. usage: full.sh <tag> [env TODD_SPIKE_R via -e]
tag=$1
/s/dev.sh apply-$tag || exit 2
/s/run-tests.sh todd $tag -count=1 -timeout 30m ./...
st=$?
chown -R 1000:1000 /s/out
exit $st
