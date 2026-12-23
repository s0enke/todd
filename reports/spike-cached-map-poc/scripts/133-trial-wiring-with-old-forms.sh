export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff only: the wiring and the old forms that call it leave runner together
cd /w/internal/runner
rf -diff 'mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap github.com/s0enke/todd/internal/runwire
' > /w/.poc/133.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/133.out | cut -c1-170 | head -60; echo "diff lines: $(wc -l < /w/.poc/133.out)"
