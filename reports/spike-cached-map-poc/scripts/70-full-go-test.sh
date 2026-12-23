export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go vet ./... && echo VET-OK
go test -count=1 ./... 2>&1 | grep -v "no test files" > /tmp/t.txt; echo "ok: $(grep -c '^ok' /tmp/t.txt) FAIL: $(grep -c '^FAIL' /tmp/t.txt)"
grep -v '^ok' /tmp/t.txt | tail -50
