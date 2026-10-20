#!/bin/bash
# Run from poc/symbolic: Go only in Docker, z3 in the todd-z3 image (see Dockerfile).
set -e
docker build -q -t todd-z3 . >/dev/null
rm -rf out
docker run --rm -u "$(id -u):$(id -g)" -e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOTOOLCHAIN=auto -v "$PWD":/w -w /w golang:1.24-bookworm go run .
for f in out/*.smt2; do
  r=$(docker run --rm -i todd-z3 -in < "$f" || true)
  v=$(echo "$r" | head -1)
  case $v in
    unsat) verdict="EQUIVALENT (proven)";;
    sat) m=""
       for kv in $(echo "$r" | tr -d '\n' | sed -E 's/  +/ /g' | grep -oE 'define-fun [a-z]+ \(\) \(_ BitVec 64\) #x[0-9a-f]+' | awk '{print $2 "=" $NF}'); do
         m="$m ${kv%%=*}=$((16#${kv##*#x}))"
       done
       verdict="differs at$m";;
    *) verdict="?? $v";;
  esac
  printf '%-40s %s\n' "$(head -1 "$f" | cut -c3-)" "$verdict"
done
