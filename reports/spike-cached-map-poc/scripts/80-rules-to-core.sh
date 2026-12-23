export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf exports the four rules their tests call, then moves the staleness rules and the tree scan (production code) to the core package staleness.
cd internal/runport/cached
rf 'mv removedOnly RemovedOnly; mv withoutImports WithoutImports; mv linked Linked; mv newPackage NewPackage' > /tmp/o1.txt 2>&1; echo "export rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /tmp/o1.txt | head -5
rf 'mv Shaper declarer Scan StaleThrough StaleBy StaleWith staleIn unseenLines constUsers typeUsers convertedAt usersOf unseenChanged changes preLayout testFileChanges shapeChanges skeletonChanged Linked kept imported Gone Fallback packagesIn ImportsChanged importsNew AffectedThrough AffectedWith outsideWhole set ranAny ranIn NewPackage Moved answered answeredChanged RemovedOnly importsOf WithoutImports grewOnly github.com/s0enke/todd/internal/staleness' > /tmp/o.txt 2>&1; echo "move rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | cut -c1-300 | head -30
cd /w; chown -R 1000:1000 internal cmd
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
echo "staleness imports: $(go list -f '{{join .Imports " "}}' ./internal/staleness | tr ' ' '\n' | grep todd | sed 's|.*/internal/||' | tr '\n' ' ')"
echo "cached imports: $(go list -f '{{join .Imports " "}}' ./internal/runport/cached | tr ' ' '\n' | grep todd | sed 's|.*/internal/||' | tr '\n' ' ')"
echo "prod importers of cached: $(go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep 'runport/cached' | cut -d: -f1 | grep -v 'runport/cached$' | sed 's|.*/internal/||' | tr '\n' ' ')"
