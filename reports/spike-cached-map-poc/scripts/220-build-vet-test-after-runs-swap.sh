export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; gofmt -l internal cmd; go build ./... 2>&1 | head -20; echo BUILD-DONE; go vet ./internal/testrun/... ./internal/runwire/ 2>&1 | head -20; echo VET-DONE
go test -count=1 ./internal/testrun/cached/ 2>&1 | tail -12
