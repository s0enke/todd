export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
GOFLAGS=-buildvcs=false go vet ./... && echo VET-OK
GOFLAGS=-buildvcs=false go test -count=1 ./... > /w/.poc/90-full.txt 2>&1; echo "rc=$?"
grep -c "^ok" /w/.poc/90-full.txt; grep -E "^(FAIL|--- FAIL|panic)" /w/.poc/90-full.txt | head -30
