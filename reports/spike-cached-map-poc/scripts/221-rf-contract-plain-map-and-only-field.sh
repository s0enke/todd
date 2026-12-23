export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/testrun/plain
rf 'ex . {
  import "github.com/s0enke/todd/internal/testrun"
  var p PlainMaps
  var root string
  p.Map(testrun.MapQ{Root: root}) -> p.Units(root, nil, nil)
}' > /w/.poc/221-ex.out 2>&1; echo "ex rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/221-ex.out | head -5
rf 'rm PlainMaps.Map PassesStored.Map' > /w/.poc/221-rm.out 2>&1; echo "rm methods rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/221-rm.out | head -8
cd /w; chown -R 1000:1000 internal cmd
grep -n "func (p \(PlainMaps\|PassesStored\))" internal/testrun/plain/mapsport.go; grep -n "Units(root, nil, nil)\|\.Map(" internal/testrun/plain/*.go
go build ./... 2>&1 | head -10; echo BUILD-DONE
