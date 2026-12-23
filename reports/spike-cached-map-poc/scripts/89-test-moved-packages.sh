export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
GOFLAGS=-buildvcs=false go test -count=1 ./internal/staleness ./internal/runport/... ./internal/covermap ./internal/cachedir 2>&1 | tail -15
