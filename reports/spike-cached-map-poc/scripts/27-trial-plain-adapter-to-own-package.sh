export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Trial: can rf move the plain adapter and the wiring out of runner now?
cd internal/runner
rf -diff 'mv plainMaps plainMaps.Map copies copies.of copies.remove passesStored passesStored.Map github.com/s0enke/todd/internal/runport/real' 2>&1 | grep -v '^[-+ @]' | head -30
echo "rc=$?"
grep -n "^func (" mapsport.go
