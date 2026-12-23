export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go test -count=1 ./internal/runport/plain/ ./internal/runwire/ 2>&1 | tail -6
# does the moved test pin the line it was moved for? drop "|| timedOut" in the plain adapter and run it again
cp internal/runport/plain/mapsport.go /tmp/m.go
sed -i 's/err != nil || timedOut {/err != nil {/' internal/runport/plain/mapsport.go
echo "== with the timeout clause removed:"; go test -count=1 -run TestCoverageMapTimedOutIsProblem ./internal/runport/plain/ 2>&1 | tail -5
cp /tmp/m.go internal/runport/plain/mapsport.go; chown -R 1000:1000 internal; git -C /w diff --stat 2>/dev/null | tail -1
