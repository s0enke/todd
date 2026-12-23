export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
echo "gofmt:"; gofmt -l internal/runport internal/runner/mapsport.go internal/runner/run.go internal/covcache/check.go internal/check/check.go internal/result/result.go
go build ./... && echo BUILD-OK
go vet ./internal/runner ./internal/runport/... ./internal/covcache ./internal/check ./internal/result && echo VET-OK
go test -count=1 ./internal/runport/... ./internal/covcache ./internal/runner 2>&1 | tail -30
