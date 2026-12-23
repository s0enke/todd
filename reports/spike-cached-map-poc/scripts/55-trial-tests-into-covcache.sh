export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd internal/runport/cached
rf -diff 'mv keptMaps keptMaps.of keeping calc add both withTest TestMapsKeepsItsMapsInFiles TestMapsWithoutKeptMapAsksEveryUnit TestMapsWithoutStaleUnitAsksNothing TestMapsAsksOnlyTheUnitsAskedBesideIt TestMapsAsksOnlyTheStaleUnits TestMapsInnerProblemSavesNoMap TestMapsOfTheTreeAskedLastIsLatest TestMapsScanProblemAsksNothing TestMapsOfSomeUnitsGoesThrough  github.com/s0enke/todd/internal/covcache' > /tmp/o.txt 2>&1; echo "rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | head -30; echo "diff lines: $(wc -l < /tmp/o.txt)"
