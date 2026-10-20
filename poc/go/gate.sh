#!/bin/sh
# #7 acceptance: each s* is a red tree (the test and a wrong stub, committed),
# and f.go is the production edit that turns it green. todd check says whether
# the gate lets the edit through. Run from the repo root inside the toolchain:
#   docker compose run --rm -T go sh poc/go/gate.sh
set -eu
go build -buildvcs=false -o /tmp/todd ./cmd/todd
for s in poc/go/s[0-9]*/; do
  n=$(basename "$s")
  d=$(mktemp -d)
  printf 'module poc\n\ngo 1.24\n' > "$d/go.mod"
  cp "$s/f_test.go" "poc/go/stubs/$n/f.go" "$d/"
  (cd "$d" && git init -q && git add . && git -c user.name=t -c user.email=t@t commit -q -m start)
  out=$(TODD_TEST_TIMEOUT=60s /tmp/todd check "$d" f.go < "$s/f.go")
  echo "$n $out"
done
