#!/bin/bash
# spike.sh: the linker-reachability spike (see ../linker-reachability-spike.md).
#
#   WORK=/some/scratch TODD=/a/todd/checkout ./spike.sh setup
#   WORK=... TODD=... ./spike.sh todd [EDIT...]   # edits from edits.py, default all
#   WORK=... TODD=... ./spike.sh demo [EDIT...]   # edits from edits_demo.py, with go test as ground truth
#   WORK=... ./spike.sh table                     # one row per edit, as results.txt
#
# Needs go and python3 on PATH. It writes nothing outside WORK. Each edit is
# applied to a copy of the base tree. todd's own rule code then answers for it
# (harness: the edit gate and covcache's change rules, no test run), and so
# does the linker (linkcheck: every package's test binary built with
# -trimpath -gcflags=all=-l, content ID and symbols compared with the base).
set -eu
HERE=$(cd "$(dirname "$0")" && pwd)
: "${WORK:?set WORK to a scratch dir}"
export CGO_ENABLED=${CGO_ENABLED:-0}

pkgs() { (cd "$1" && go list -f '{{.ImportPath}} {{.Dir}}' ./... | sed "s| $1/| |; s| $1\$| .|") > "$2"; }

run() { # run BASE BASEOUT PKGS EDITS NAME...
  local base=$1 baseout=$2 pk=$3 cat=$4; shift 4
  for name in "$@"; do
    local line file syms w o
    line=$(python3 -I "$cat" list | awk -F'\t' -v n="$name" '$1==n')
    file=$(echo "$line" | cut -f3); syms=$(echo "$line" | cut -f4)
    w=$WORK/edits/$name; o=$WORK/out/$name; rm -rf "$w" "$o"; mkdir -p "$o" "$WORK/edits"; cp -r "$base" "$w"
    python3 -I "$cat" apply "$name" "$w"
    (cd "$WORK/harnesstree/internal/covcache" && SPIKE_BEFORE=$base SPIKE_AFTER=$w SPIKE_FILE=$file SPIKE_PKGS=$pk \
      SPIKE_FLIP=$WORK/bin/flip SPIKE_OUT=$o/todd.json "$WORK/bin/harness.test" -test.run '^TestSpike$' > "$o/harness.log" 2>&1)
    "$WORK/bin/linkcheck" build "$w" "$o" > "$o/build.log" 2>&1
    # shellcheck disable=SC2086 # syms is a list
    "$WORK/bin/linkcheck" diff "$baseout" "$o" $syms > "$o/link.json"
    echo "$name: $(cat "$o/build.log")"
  done
}

case $1 in
setup)
  : "${TODD:?set TODD to a todd checkout}"
  mkdir -p "$WORK/bin" "$WORK/out"
  rm -rf "$WORK/base" "$WORK/harnesstree" "$WORK/demo-base"
  (cd "$TODD" && git archive HEAD) | (mkdir -p "$WORK/base" && tar -x -C "$WORK/base")
  cp -r "$WORK/base" "$WORK/harnesstree"
  cp "$HERE"/harness/*.go "$WORK/harnesstree/internal/covcache/"
  (cd "$WORK/harnesstree" && go test -tags linkerspike -c -o "$WORK/bin/harness.test" ./internal/covcache)
  mkdir -p "$WORK/flipsrc" && cp "$WORK/base/internal/lang/golang/flip/main.go" "$WORK/flipsrc/"
  (cd "$WORK/flipsrc" && printf 'module flip\n\ngo 1.25\n' > go.mod && go build -o "$WORK/bin/flip" .)
  (cd "$HERE" && go build -o "$WORK/bin/linkcheck" ./linkcheck)
  cp -r "$HERE/demo" "$WORK/demo-base"
  pkgs "$WORK/base" "$WORK/pkgs.txt"; pkgs "$WORK/demo-base" "$WORK/pkgs_demo.txt"
  "$WORK/bin/linkcheck" build "$WORK/base" "$WORK/out/base"
  "$WORK/bin/linkcheck" build "$WORK/demo-base" "$WORK/out/demo-base"
  ;;
todd)
  shift; names=("$@"); [ ${#names[@]} -eq 0 ] && mapfile -t names < <(python3 -I "$HERE/edits.py" list | cut -f1)
  run "$WORK/base" "$WORK/out/base" "$WORK/pkgs.txt" "$HERE/edits.py" "${names[@]}"
  ;;
demo)
  shift; names=("$@"); [ ${#names[@]} -eq 0 ] && mapfile -t names < <(python3 -I "$HERE/edits_demo.py" list | cut -f1)
  run "$WORK/demo-base" "$WORK/out/demo-base" "$WORK/pkgs_demo.txt" "$HERE/edits_demo.py" "${names[@]}"
  for n in "${names[@]}"; do
    (cd "$WORK/edits/$n" && echo "$n tests: $(go test -count=1 ./... 2>&1 | grep -E -- '--- FAIL|^ok|^FAIL' | grep -v '^FAIL$' | tr '\n' ' ')") | tee "$WORK/out/$n/tests.txt"
  done
  ;;
q90) # removes the method t-method-old added: run "todd t-method-old" first
  run "$WORK/edits/t-method-old" "$WORK/out/t-method-old" "$WORK/pkgs.txt" "$HERE/edits_q90.py" t-remove-method
  ;;
table)
  python3 -I "$HERE/summarize.py" "$WORK" "$HERE/edits.py" "$HERE/edits_q90.py" "$HERE/edits_demo.py"
  ;;
esac
