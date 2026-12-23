export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gofmt -w $(gofmt -l internal cmd *.go); chown -R 1000:1000 internal cmd *.go 2>/dev/null; gofmt -l internal cmd *.go | wc -l
go build ./... && echo BUILD-OK; go vet ./... 2>&1 | tail -6; echo VET-DONE
go test -count=1 ./internal/testrun/... ./internal/covermap/ ./internal/staleness/ ./internal/runwire/ 2>&1 | tail -8
