export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf moves the caching adapter's tests and their helpers into covcache.
cd internal/runport/cached
rf 'mv keptMaps keeping calc add both withTest  TestMapsKeepsItsMapsInFiles TestMapsWithoutKeptMapAsksEveryUnit TestMapsWithoutStaleUnitAsksNothing TestMapsAsksOnlyTheUnitsAskedBesideIt TestMapsAsksOnlyTheStaleUnits TestMapsInnerProblemSavesNoMap TestMapsOfTheTreeAskedLastIsLatest TestMapsScanProblemAsksNothing TestMapsOfSomeUnitsGoesThrough  github.com/s0enke/todd/internal/covcache' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/covcache ./internal/runner ./internal/runport/... && echo VET-OK
wc -l internal/runport/cached/*; ls internal/covcache | grep -i maps
