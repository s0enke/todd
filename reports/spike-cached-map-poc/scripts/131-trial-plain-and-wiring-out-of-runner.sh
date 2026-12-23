export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff only: the plain adapter to its own package, the wiring to a wiring package
cd /w/internal/runner
rf -diff 'mv plainMaps plainMaps.Map passesStored passesStored.Map copies copies.of copies.remove github.com/s0enke/todd/internal/runport/plain
mv Maps wiredMaps wiredMaps.Map Kept github.com/s0enke/todd/internal/runwire
' > /w/.poc/131.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/131.out | head -40; echo "diff lines: $(wc -l < /w/.poc/131.out)"; grep '^+++' /w/.poc/131.out | head -40
