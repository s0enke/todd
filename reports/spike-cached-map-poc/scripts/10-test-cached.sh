export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w && gofmt -l internal/runport internal/runner/mapreal.go internal/runner/run.go; go vet ./internal/runport/... && go test -count=1 -v ./internal/runport/... 2>&1 | grep -E "^(=== RUN|--- |ok|FAIL|PASS|\s+\S+_test.go)" 
