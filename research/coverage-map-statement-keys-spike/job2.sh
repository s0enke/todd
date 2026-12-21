#!/bin/sh
# job2.sh: control for M2's two differing units: T1 run twice more (K1b, K1c).
set -u
R=/s/results
export GOFLAGS="-buildvcs=false -trimpath" GOMAXPROCS=3 SPIKE_SLOTS=3
trap 'chown -R 1000:1000 /s/results 2>/dev/null' EXIT
(cd /s/w/tool && go build -o /tmp/spike214 ./cmd/spike214) || { echo "BUILD FAILED"; exit 1; }
for n in b c; do
  rm -rf /tmp/t && cp -a /s/w/t1 /tmp/t && cd /tmp/t || exit 1
  cp /s/w/jobs/only.json .todd-units/only.json
  go run ./.todd-units/main.go 15m >$R/k1$n.json 2>$R/k1$n.json.log; echo "k1$n rc=$?"
  /tmp/spike214 m2 /s/w/t0 /s/w/t1 $R/k0.json $R/k0b.json $R/k1$n.json $R/perturbed.json >$R/m2-k1$n.txt 2>&1; echo "m2 k1$n rc=$?"
done
