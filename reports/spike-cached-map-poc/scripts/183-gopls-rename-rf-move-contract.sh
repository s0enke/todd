export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
f=internal/testrun/cached/store_test.go
go vet ./internal/testrun/cached/ && echo VET-OK-BEFORE
l=$(grep -n "^func newFunction" $f | cut -d: -f1)
gopls rename -w $f:$l:6 KeptMapsContract; echo "gopls rc=$?"
cd /w/internal/testrun/cached
rf 'mv KeptMapsContract github.com/s0enke/todd/internal/testrun/testruntest' > /w/.poc/183.out 2>&1; echo "rf rc=$?"; head -8 /w/.poc/183.out
cd /w; chown -R 1000:1000 internal; ls internal/testrun/testruntest; grep -n "^func \|KeptMapsContract" internal/testrun/testruntest/*.go internal/testrun/cached/store_test.go | cut -c1-170
go build ./... && echo BUILD-OK; go vet ./internal/testrun/... && echo VET-OK
