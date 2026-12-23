export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w && go vet ./... && echo VET-OK; go test -count=1 ./... 2>&1 | grep -v "no test files"; echo "done"
