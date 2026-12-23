export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
gofmt -l internal/runport; go build ./... || exit 1
# rf rewrites base's reads and writes of the last-green map file, tests included, to ask the port.
cd /w/internal/base
rf 'ex . {
  import "github.com/s0enke/todd/internal/cachedir"
  import "github.com/s0enke/todd/internal/runner"
  import "github.com/s0enke/todd/internal/covermap"
  var root, name string
  var m covermap.Cache
  cachedir.Write(root, name, m) -> runner.Kept().SaveLastGreen(root, m)
  cachedir.Read[covermap.Cache](root, name) -> runner.Kept().LastGreen(root)
}' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/base ./internal/runport/... && echo VET-OK
echo "map file uses left in base:"; grep -rn "mapFile\|last-green-map" internal --include=*.go | cut -c1-130
