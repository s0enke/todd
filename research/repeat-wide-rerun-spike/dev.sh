#!/bin/sh
# SPIKE #1633. Runs in the container, cwd /s/todd (the scratch clone):
# resets the clone to its commit, applies the prototype, builds, exports the
# diff, then runs `go test` with the given args (if any).
# usage: dev.sh <tag> [go test args...]
tag=$1; shift
export TODD_EXEC=
export TODD_METRICS=/s/out/metrics-$tag.jsonl
git config --global --add safe.directory '*'
cd /s/todd || exit 2
git checkout -q -- . && git clean -fdq . || exit 2
perl /s/patches/apply.pl || exit 2
gofmt -w internal/check/spike1633*_test.go internal/result/proven.go internal/runner/spike1633.go internal/covcache/proven.go || exit 2
gofmt -l internal
go build ./... || exit 2
go vet ./internal/covcache ./internal/result ./internal/check ./internal/runner || exit 2
git add -N . && git diff > /s/patches/prototype.patch && git reset -q
chown 1000:1000 /s/patches/prototype.patch
echo "diff: $(wc -l < /s/patches/prototype.patch) lines"
[ $# -eq 0 ] && exit 0
start=$(date +%s)
go test "$@" > /s/out/test-$tag.txt 2>&1
st=$?
echo "exit=$st secs=$(( $(date +%s) - start ))" | tee /s/out/test-$tag.exit
chown -R 1000:1000 /s/out
exit $st
