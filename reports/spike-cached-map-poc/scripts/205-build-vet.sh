export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; gofmt -l internal cmd | head; go build ./... 2>&1 | head -20; echo BUILD-DONE; go vet ./... 2>&1 | head -30; echo VET-DONE
