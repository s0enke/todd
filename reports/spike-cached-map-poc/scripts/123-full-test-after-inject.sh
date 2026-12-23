export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
export GOFLAGS=-buildvcs=false
go test -count=1 ./... > .poc/123-full.txt 2>&1; echo "rc=$?"
echo "ok: $(grep -c '^ok' .poc/123-full.txt)"; grep -E "^(FAIL|--- FAIL|panic)" .poc/123-full.txt | head -40
