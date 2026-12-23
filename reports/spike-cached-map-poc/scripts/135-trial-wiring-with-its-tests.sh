export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff only: the wiring, the old forms and the tests that call them leave runner together
cd /w/internal/runner
tests=$(tr '\n' ' ' < /w/.poc/wire-tests.txt)
rf -diff "mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap $tests github.com/s0enke/todd/internal/runwire
" > /w/.poc/135.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/135.out | cut -c1-170 | head -90; echo "diff lines: $(wc -l < /w/.poc/135.out)"
