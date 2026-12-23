export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls drops the imports run.go no longer needs; build and vet.
gopls imports -w internal/runner/run.go && gofmt -l internal/runner; go build ./... && go vet ./internal/runner && echo OK
