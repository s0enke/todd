export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gofmt -w internal/testrun; chown -R 1000:1000 internal; gofmt -l internal cmd *.go | wc -l
go build ./... && echo BUILD-OK; go vet ./... 2>&1 | tail -5; echo VET-DONE
go test -count=1 ./internal/testrun/... ./internal/runwire/ ./internal/base/ ./internal/refactor/ 2>&1 | tail -12
