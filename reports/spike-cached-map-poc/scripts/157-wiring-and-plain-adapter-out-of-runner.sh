export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf, two runs: the wiring and the old forms to the wiring package; then the plain adapter and the outcome-store decorator to their own adapter package
cd /w/internal/runner
rf "mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap github.com/s0enke/todd/internal/runwire" > /w/.poc/157a.out 2>&1; echo "rf run 1 rc=$?"; head -8 /w/.poc/157a.out | cut -c1-200
cd /w; chown -R 1000:1000 internal; go build ./... && echo BUILD-OK-1
cd /w/internal/runner
rf "mv PlainMaps PlainMaps.Map PassesStored PassesStored.Map Copies Copies.Of Copies.Remove github.com/s0enke/todd/internal/runport/plain" > /w/.poc/157b.out 2>&1; echo "rf run 2 rc=$?"; head -8 /w/.poc/157b.out | cut -c1-200
cd /w; chown -R 1000:1000 internal; go build ./... && echo BUILD-OK-2; echo "vet lines: $(go vet ./... 2>&1 | grep -vc '^#')"; go vet ./... 2>&1 | grep -v '^#' | head
ls internal/runwire internal/runport/plain 2>&1 | grep -v _test | head -30
echo "runner imports of ports/adapters:"; go list -f '{{join .Imports "\n"}}' ./internal/runner | grep "todd/internal/runport" 
echo "who imports runwire (prod):"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "internal/runwire" | cut -d: -f1 | grep -v "runwire$"
echo "who imports runport/plain or cached (prod):"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep -E "runport/(plain|cached)" | cut -d: -f1 | grep -vE "runport/(plain|cached)$"
echo "who imports them in tests:"; go list -f '{{.ImportPath}}: {{join .TestImports " "}} {{join .XTestImports " "}}' ./... | grep -E "runport/(plain|cached)|internal/runwire" | cut -d: -f1
for f in $(find internal -name '*.go'); do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && echo "only a package line: $f"; done; true
