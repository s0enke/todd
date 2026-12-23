export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf exports the unit index (the staleness rules keep using it), then moves the questions the core asks of a map to internal/covermap.
cd internal/covcache
rf 'mv indexOf IndexOf
mv unitIndex UnitIndex
mv UnitIndex.covering UnitIndex.Covering
mv UnitIndex.called UnitIndex.Called
mv RanBy Reaching Covering Green FirstFailed Unrun Plan PlanAgainst CoveringTests RanLines Kept PackageOf ranLine UnitIndex UnitIndex.Covering UnitIndex.Called UnitIndex.of IndexOf github.com/s0enke/todd/internal/covermap' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./... 2>&1 | head -20 && echo VET-DONE
ls internal/covermap; wc -l internal/covermap/*.go | tail -1
echo "covermap imports:"; go list -f '{{join .Imports " "}}' ./internal/covermap
echo "packages that still import covcache:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "internal/covcache" | cut -d: -f1 | grep -v "internal/covcache$"
