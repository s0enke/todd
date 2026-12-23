export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
gofmt -l internal/runport internal/runner; go vet ./internal/runport/... ./internal/runner && go test -count=1 -v ./internal/runport/... 2>&1 | grep -E "^(=== RUN|--- |ok|FAIL|PASS|\s+\S+_test.go)" | grep -v "=== RUN"
