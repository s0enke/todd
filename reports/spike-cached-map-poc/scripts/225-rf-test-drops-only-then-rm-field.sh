export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/refactor
rf 'ex . {
  import "github.com/s0enke/todd/internal/testrun"
  var q testrun.MapQ
  q.Only != nil || q.Also != nil || q.All -> q.Also != nil || q.All
}' > /w/.poc/225-ex.out 2>&1; echo "ex rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/225-ex.out | head -5
cd /w/internal/testrun
rf 'rm MapQ.Only' > /w/.poc/225-only.out 2>&1; echo "rm MapQ.Only rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/225-only.out | head -8
cd /w; chown -R 1000:1000 internal cmd
gofmt -l internal cmd; go build ./... 2>&1 | head -10; echo BUILD-DONE; go vet ./... 2>&1 | head -20; echo VET-DONE
sed -n '/^type MapQ struct/,/^}/p' internal/testrun/maps.go
echo "Only left: $(grep -rnE --include=*.go '\bOnly:|\.Only\b' internal cmd | grep -v 'asked\|Asked' | wc -l)"
go test -count=1 ./internal/testrun/... ./internal/runwire/ ./internal/refactor/ -run 'TestPassingNow|TestMaps|TestCoverage|TestKept' 2>&1 | tail -8
