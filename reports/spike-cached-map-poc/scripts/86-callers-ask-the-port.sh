export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf rewrites every call of the adapter's store functions in the core, tests included, to ask the port.
cd /w/internal/check
rf 'ex . ../base ../result ../refactor ../mutation {
  import "github.com/s0enke/todd/internal/runport/cached"
  import "github.com/s0enke/todd/internal/runner"
  import "github.com/s0enke/todd/internal/runport"
  import "github.com/s0enke/todd/internal/covermap"
  var root, dir string
  var t covermap.Tree
  var c covermap.Cache
  cached.Load(root) -> runner.Kept().Latest(root)
  cached.Nearest(root, t) -> runner.Kept().Nearest(root, t)
  cached.LoadHead(root) -> runner.Kept().Head(root)
  cached.SaveHead(root, c) -> runner.Kept().SaveHead(root, c)
  cached.Save(root, c) -> runner.Kept().Save(root, c)
  cached.CopyHead(root, dir) -> runport.CopyHead(runner.Kept(), root, dir)
  cached.HeadAsLatest(root, dir) -> runport.HeadAsLatest(runner.Kept(), root, dir)
}' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/... && echo VET-OK
echo "adapter store calls left outside the adapter:"; grep -rn "cached\.\(Load\|Nearest\|LoadHead\|SaveHead\|Save\|CopyHead\|HeadAsLatest\)(" internal cmd --include=*.go | cut -c1-120
echo "importers of the adapter (production):"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "runport/cached" | cut -d: -f1 | grep -v "runport/cached$"
echo "importers of the adapter (tests):"; go list -f '{{.ImportPath}}: {{join .TestImports " "}} {{join .XTestImports " "}}' ./... | grep "runport/cached" | cut -d: -f1
