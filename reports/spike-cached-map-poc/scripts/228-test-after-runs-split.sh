export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; gofmt -l internal cmd; go vet ./... 2>&1 | head -10; echo VET-DONE
go test -count=1 ./internal/testrun/... ./internal/runwire/ ./internal/refactor/ ./internal/base/ ./internal/added/ 2>&1 | tail -10
