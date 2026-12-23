export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; gofmt -l internal cmd | head; go vet ./internal/added/ && echo VET-OK
go test -count=1 -run 'TestOfAsksItsBrokerForTheMaps' -v ./internal/added/ 2>&1 | tail -12
