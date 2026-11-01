#!/bin/bash
# Builds the PoC's programs into /tmp/poc329/bin. The sources are kept as
# .txt: Go files in a nested module make todd's guard take their dirs for
# packages of todd's module (the build fails, the tree goes amber).
# Usage: run where Go is, e.g. $TODD_EXEC bash poc/329-q71-cache/build.sh
set -eu
src=$(cd "$(dirname "$0")" && pwd)
rm -rf /tmp/poc329 && mkdir -p /tmp/poc329/bin
cp "$src/go.mod.txt" /tmp/poc329/go.mod && cp "$src/go.sum.txt" /tmp/poc329/go.sum
for d in store replay gocache; do
  mkdir -p /tmp/poc329/$d && cp "$src/$d/main.go.txt" /tmp/poc329/$d/main.go
done
cd /tmp/poc329 && for d in store replay gocache; do go build -o bin/$d ./$d; done
