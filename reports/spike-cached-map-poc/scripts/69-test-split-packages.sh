export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go test -count=1 ./internal/covermap ./internal/cachedir ./internal/runport/... ./internal/testedit ./internal/weakened ./internal/cycle 2>&1 | tail -20
