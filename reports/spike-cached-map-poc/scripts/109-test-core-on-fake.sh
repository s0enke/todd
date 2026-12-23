export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
gofmt -l internal/base internal/runport
GOFLAGS=-buildvcs=false go test -count=1 -run 'TestMapAsksThePortItIsHanded' -v ./internal/base 2>&1 | grep -E "^\s*(--- |ok|FAIL|PASS)"
GOFLAGS=-buildvcs=false go test -count=1 ./internal/runport/... ./internal/covermap ./internal/staleness 2>&1 | tail -6
