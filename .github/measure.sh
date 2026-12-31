#!/bin/bash
# Temporary (#2234): the time of the edit check of main and of the branch, on
# the project of swapped (startbindings_test.go). Runs in the go container.
# Each round makes a new edit (a new tree) and undoes it (a tree with a kept
# map). The two sides take turns.
set -euo pipefail
out=/w/measure-out
mkdir -p "$out"
(cd /w/measure-main && go build -buildvcs=false -o /tmp/main ./cmd/todd)
(cd /w && go build -buildvcs=false -o /tmp/branch ./cmd/todd)

calc() { # the answer of Other
  printf 'package calc\n\nimport x "example.com/m/good"\n\nfunc Do() int { return x.F() }\n\nfunc Other() int { return %s }\n' "$1"
}

project() {
  mkdir -p "$1"/{good,bad,calc}
  printf 'module example.com/m\n\ngo 1.24\n' > "$1/go.mod"
  printf 'package good\n\nfunc F() int { return 1 }\n' > "$1/good/good.go"
  printf 'package bad\n\nfunc F() int { return 2 }\n' > "$1/bad/bad.go"
  calc 7 > "$1/calc/calc.go"
  printf 'package calc\n\nimport "testing"\n\nfunc TestDo(t *testing.T) {\n\tif Do() != 1 {\n\t\tt.Fatal("want 1")\n\t}\n}\n\nfunc TestOther(t *testing.T) {\n\tif Other() != 7 {\n\t\tt.Fatal("want 7")\n\t}\n}\n' > "$1/calc/calc_test.go"
  git -C "$1" init -q
  git -C "$1" add .
  git -C "$1" -c user.name=measure -c user.email=measure@example.com commit -q -m fixture
}

edit() { # side, case, the answer of Other
  local home=/tmp/home-$1 root=/tmp/project-$1
  calc "$3" > /tmp/new.go
  env HOME="$home" XDG_CACHE_HOME="$home/cache" TODD_CACHE="$home/outcomes" \
    TODD_METRICS="$home/metrics.jsonl" TODD_EXEC= TODD_MUTANTS=off TODD_TEST_TIMEOUT=5m \
    "/tmp/$1" check "$root" calc/calc.go < /tmp/new.go > /tmp/verdict.json
  cat /tmp/verdict.json
  cp /tmp/new.go "$root/calc/calc.go"
  printf '{"side":"%s","case":"%s","check":%s}\n' "$1" "$2" \
    "$(grep '"msg":"check"' "$home/metrics.jsonl" | tail -n 1)" >> "$out/checks.jsonl"
}

for side in main branch; do
  mkdir -p "/tmp/home-$side"
  project "/tmp/project-$side"
  edit "$side" warm-up '7 + 0*1'
  edit "$side" warm-up '7 + 0*2'
  edit "$side" warm-up '7 + 0*1'
done
for i in $(seq 3 22); do
  order='main branch'
  if [ $((i % 2)) = 0 ]; then order='branch main'; fi
  for side in $order; do
    edit "$side" 'new tree' "7 + 0*$i"
    edit "$side" 'kept map' '7 + 0*1'
  done
done
