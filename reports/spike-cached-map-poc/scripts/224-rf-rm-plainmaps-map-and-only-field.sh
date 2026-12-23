export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/testrun/plain
rf 'rm PlainMaps.Map' > /w/.poc/224-rm.out 2>&1; echo "rm PlainMaps.Map rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/224-rm.out | head -8
cd /w/internal/testrun
rf 'rm MapQ.Only' > /w/.poc/224-only.out 2>&1; echo "rm MapQ.Only rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/224-only.out | head -8
cd /w; chown -R 1000:1000 internal cmd
gofmt -l internal cmd; gofmt -w internal/testrun; go build ./... 2>&1 | head -10; echo BUILD-DONE; go vet ./... 2>&1 | head -20; echo VET-DONE
sed -n '/^type MapQ struct/,/^}/p' internal/testrun/maps.go; grep -n "slices\|^func (p" internal/testrun/plain/mapsport.go
go test -count=1 ./internal/testrun/... ./internal/runwire/ 2>&1 | tail -8
