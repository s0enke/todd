export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
export GOFLAGS=-buildvcs=false
go test -count=1 ./... > .poc/111-full.txt 2>&1; echo "rc=$?"
grep -c "^ok" .poc/111-full.txt; grep -E "^(FAIL|---|panic)" .poc/111-full.txt | head -40
