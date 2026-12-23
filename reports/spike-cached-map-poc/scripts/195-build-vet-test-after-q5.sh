export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gofmt -l internal cmd *.go | wc -l; go build ./... && echo BUILD-OK; go vet ./... 2>&1 | tail -3; echo VET-DONE
go test -count=1 ./internal/covermap/ ./internal/staleness/ ./internal/testrun/... 2>&1 | tail -6
