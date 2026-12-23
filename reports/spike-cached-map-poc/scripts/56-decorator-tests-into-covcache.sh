export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf renames the test helper that clashes with a name in covcache, then moves the tests and helpers.
cd internal/runport/cached
rf 'mv keptMaps mapsOverFake' > /tmp/o1.txt 2>&1; echo "rename rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /tmp/o1.txt | head
rf 'mv mapsOverFake mapsOverFake.of keeping calc add both withTest TestMapsKeepsItsMapsInFiles TestMapsWithoutKeptMapAsksEveryUnit TestMapsWithoutStaleUnitAsksNothing TestMapsAsksOnlyTheUnitsAskedBesideIt TestMapsAsksOnlyTheStaleUnits TestMapsInnerProblemSavesNoMap TestMapsOfTheTreeAskedLastIsLatest TestMapsScanProblemAsksNothing TestMapsOfSomeUnitsGoesThrough  github.com/s0enke/todd/internal/covcache' > /tmp/o.txt 2>&1; echo "move rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/covcache ./internal/runner ./internal/runport/... && echo VET-OK
wc -l internal/runport/cached/*; ls internal/covcache | grep -i maps
