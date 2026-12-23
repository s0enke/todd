export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w && gofmt -l internal/runport; go vet ./internal/runport/... && go test -count=1 -v ./internal/runport/... 2>&1 | grep -E "^(--- |ok|FAIL|PASS|\s+\S+_test.go|#|\S+\.go:)"
