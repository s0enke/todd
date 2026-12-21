#!/bin/sh
# job.sh TAG STAGE...: the #214 option 2 spike, inside a golang container
# with the scratchpad at /s. TAG names the Go version in file names (126, 127).
#
# Start it from the host (S = the scratchpad):
#   sg docker -c "docker run --rm --cpus=3 -v $S:/s -v todd-go:/go \
#     -e GOCACHE=/go/cache -e GOTOOLCHAIN=local -w /s/poc214 \
#     golang:1.26-bookworm sh /s/poc214/job.sh 126 data m1 tool maps m2 m3 m4 m5"
#   ... golang:1.27-bookworm sh /s/poc214/job.sh 127 data m1 tool cross
#
# Stages:
#   data   block lists with no test run: results/std<TAG>/*.out (standard
#          library, compile only), results/all<TAG>/*.txt (todd, tests as code)
#   m1     2a and 2a+ against cover's NumStmt and 2b, todd and standard library
#   tool   go tool cover's list against the build's list, and its time
#   cross  2b per function under 1.26 and 1.27 (needs both all<TAG>)
#   maps   K0, K0' (T0 twice), T1 = T0 with layout-only edits, K1 (fresh on T1)
#   m2     stability; m3 two statements on a line; m4 cost; m5 #214's fixture
set -u
tag=$1
shift
R=/s/results
T0=/s/w/t0
T1=/s/w/t1
MOD=github.com/s0enke/todd/
export GOFLAGS="-buildvcs=false -trimpath" GOMAXPROCS=3 SPIKE_SLOTS=3
mkdir -p $R
trap 'chown -R 1000:1000 /s/results /s/w/t1 /s/w/tool/cmd 2>/dev/null' EXIT
go version | tee $R/goversion-$tag.txt

# The sources live in /s/poc214; they build inside the scratch copy of the
# todd module, where they can import todd's internal packages.
rm -rf /s/w/tool/cmd/spike214 && mkdir -p /s/w/tool/cmd/spike214 && cp /s/poc214/*.go /s/w/tool/cmd/spike214/ || exit 1
(cd /s/w/tool && go build -o /tmp/spike214 ./cmd/spike214) || { echo "BUILD FAILED"; exit 1; }
X=/tmp/spike214

helper() { # helper TREE OUT [only]: the patched units helper on a copy of TREE
  rm -rf /tmp/t && cp -a "$1" /tmp/t && cd /tmp/t || return 1
  [ "${3:-}" = only ] && cp /s/w/jobs/only.json .todd-units/only.json
  start=$(date +%s)
  go run ./.todd-units/main.go 15m >"$2" 2>"$2.log"
  echo "helper $1 -> $2: rc=$? in $(( $(date +%s) - start )) s"
  cd /s/poc214 || return 1
}

for stage; do
  echo "== $stage ($(date +%T))"
  case $stage in
  data)
    mkdir -p $R/std$tag
    n=0
    for p in go/ast go/parser go/printer go/types go/token go/scanner go/format go/doc go/build go/constant \
             net/http net/url encoding/json encoding/xml text/template html/template regexp regexp/syntax \
             strings bytes sort bufio fmt strconv time os/exec path/filepath text/tabwriter archive/tar \
             compress/flate math/big database/sql; do
      n=$((n+1))
      go test -run '^$' -coverprofile=$R/std$tag/$n.out $p >$R/std$tag/$n.log 2>&1 || echo "std $p failed"
    done
    echo "std: $(cat $R/std$tag/*.out | wc -l) profile lines"
    rm -rf $R/all$tag /tmp/t && cp -a $T0 /tmp/t && cd /tmp/t || exit 1
    start=$(date +%s)
    SPIKE_ALL=$R/all$tag go run ./.todd-units/main.go 15m
    echo "todd all: rc=$? in $(( $(date +%s) - start )) s, $(cat $R/all$tag/*.txt | wc -l) profile lines"
    cd /s/poc214 || exit 1
    ;;
  m1)
    $X m1 $T0 $MOD $R/all$tag/*.txt >$R/m1-todd-$tag.txt 2>&1; echo "m1 todd rc=$?"
    $X m1 "$(go env GOROOT)/src" "" $R/std$tag/*.out >$R/m1-std-$tag.txt 2>&1; echo "m1 std rc=$?"
    ;;
  tool)
    $X tool $T0 $MOD $R/all$tag/*.txt >$R/tool-$tag.txt 2>&1; echo "tool rc=$?"
    ;;
  cross)
    $X cross $T0 $MOD $R/all126 $R/all127 >$R/cross.txt 2>&1; echo "cross rc=$?"
    ;;
  maps)
    helper $T0 $R/k0.json only
    helper $T0 $R/k0b.json only
    rm -rf $T1 && cp -a $T0 $T1 || exit 1
    $X perturb $T1 $R/k0.json $R/perturbed.json >$R/perturb.txt 2>&1; echo "perturb rc=$?"
    helper $T1 $R/k1.json only
    ;;
  m2)
    $X m2 $T0 $T1 $R/k0.json $R/k0b.json $R/k1.json $R/perturbed.json >$R/m2.txt 2>&1; echo "m2 rc=$?"
    ;;
  m3)
    $X m3 $T0 $MOD $R/k0.json $R/all$tag/*.txt >$R/m3.txt 2>&1; echo "m3 rc=$?"
    ;;
  m4)
    $X m4 $T0 $R/k0.json >$R/m4.txt 2>&1; echo "m4 rc=$?"
    ;;
  m5)
    $X m5 >$R/m5-$tag.txt 2>&1; echo "m5 rc=$?"
    ;;
  *)
    echo "unknown stage $stage"
    ;;
  esac
done
