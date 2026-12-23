export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf merges the caching adapter into covcache: the adapter and its store port, then its tests with their helpers.
cd internal/runport/cached
rf 'mv kept keptMaps' 2>&1 | head
rf 'mv Maps Maps.Map Scanned Store github.com/s0enke/todd/internal/covcache' 2>&1 | head -30
echo "--- tests ---"
rf 'mv keptMaps keptMaps.of keeping calc add both withTest TestMapsKeepsItsMapsInFiles TestMapsWithoutKeptMapAsksEveryUnit TestMapsWithoutStaleUnitAsksNothing TestMapsAsksOnlyTheUnitsAskedBesideIt TestMapsAsksOnlyTheStaleUnits TestMapsInnerProblemSavesNoMap TestMapsOfTheTreeAskedLastIsLatest TestMapsScanProblemAsksNothing TestMapsOfSomeUnitsGoesThrough  github.com/s0enke/todd/internal/covcache' 2>&1 | head -40
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/covcache ./internal/runner ./internal/runport/... && echo VET-OK
ls internal/runport/cached internal/runport; echo "covcache imports: $(go list -f '{{join .Imports " "}}' ./internal/covcache | tr ' ' '\n' | grep todd | tr '\n' ' ')"
