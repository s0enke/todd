export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf names the rules and their port and moves both into a new package that runner imports.
cd internal/runner && rf 'mv MapRuns Real
mv coverageRun Map
mv Real Map ../runport/cached' || exit 1
cd /w && go build ./... && go vet ./internal/runner ./internal/runport/... && echo OK && ls internal/runport/cached && go list -f '{{join .Imports " "}}' ./internal/runport/cached
