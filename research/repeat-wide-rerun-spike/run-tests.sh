#!/bin/sh
# usage: run-tests.sh <clone-dir-name> <tag> [go test args...]; runs in the container, cwd /s/<clone>
# CI's form (Makefile GOTEST with GOTEST_JSON): go test -json -count=1 -timeout 30m ./... 
clone=$1; tag=$2; shift 2
cd /s/$clone || exit 2
export TODD_METRICS=/s/out/metrics-$tag.jsonl
go version
start=$(date +%s)
go test -json "$@" > /s/out/test-$tag.jsonl 2> /s/out/test-$tag.stderr
st=$?
echo "exit=$st secs=$(( $(date +%s) - start ))" | tee /s/out/test-$tag.exit
exit $st
