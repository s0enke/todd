export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/testrun/testruntest; export GOFLAGS=-buildvcs=false
rf 'mv KeptMapsContract contract.go' > /w/.poc/184.out 2>&1; echo "rf rc=$?"; head -8 /w/.poc/184.out
cd /w; chown -R 1000:1000 internal
for f in internal/testrun/testruntest/*.go; do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && rm "$f" && echo "removed empty $f"; done
ls internal/testrun/testruntest; head -12 internal/testrun/testruntest/contract.go
go build ./... && echo BUILD-OK; go vet ./internal/testrun/... && echo VET-OK
