export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
gofmt -l internal/runport internal/runner; go build ./... && go vet ./internal/runport/... ./internal/runner && echo VET-OK
