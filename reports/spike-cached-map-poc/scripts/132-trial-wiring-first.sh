export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff only: the wiring leaves runner first, then the plain adapter
cd /w/internal/runner
rf -diff 'mv Maps wiredMaps wiredMaps.Map Kept github.com/s0enke/todd/internal/runwire
mv plainMaps plainMaps.Map passesStored passesStored.Map copies copies.of copies.remove github.com/s0enke/todd/internal/runport/plain
' > /w/.poc/132.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/132.out | head -40; echo "diff lines: $(wc -l < /w/.poc/132.out)"; grep '^+++' /w/.poc/132.out | sed 's|^+++ b/||' | awk -F/ '{print $1"/"$2"/"$3}' | sort | uniq -c | head -30
grep -n "^+func\|^+type" /w/.poc/132.out | cut -c1-150 | head -30
