export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
gofmt -l internal/refactor/passingnow_test.go internal/refactor/lastgreen.go internal/runport
go vet ./internal/refactor && echo VET-OK
go test -count=1 -run 'TestPassingNow' -v ./internal/refactor 2>&1 | tail -12
