export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gofmt -l internal cmd *.go | head; go build ./... && echo BUILD-OK; go vet ./... 2>&1 | tail -8 && echo VET-DONE
