#!/bin/sh
# For each case: inline every call of the helper with gopls, print the result.
set -e
for c in A B C; do
  helper=$(case $c in A) echo mul;; B) echo sum;; C) echo gross;; esac)
  cd /i/$c/after
  i=0
  while line=$(grep -n "[^c] $helper(\|[(*] *$helper(\|= $helper(\|return $helper(" p.go | grep -v "^.*func $helper" | head -1 | cut -d: -f1) && [ -n "$line" ] && [ $i -lt 5 ]; do
    col=$(sed -n "${line}p" p.go | awk -v h="$helper(" '{print index($0,h)}')
    /go/bin/gopls codeaction -kind=refactor.inline.call -exec -write p.go:$line:$col >/dev/null 2>/tmp/err || { echo "$c: gopls failed: $(cat /tmp/err)"; break; }
    i=$((i+1))
  done
  echo "===== $c after inlining $i call(s):"; cat p.go
done
