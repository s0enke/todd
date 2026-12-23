export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf rewrites the tests of four packages that read or write the last-green map file to ask the port.
cd /w/internal/base
rf 'ex . ../check ../result ../refactor {
  import "github.com/s0enke/todd/internal/cachedir"
  import "github.com/s0enke/todd/internal/runner"
  import "github.com/s0enke/todd/internal/covermap"
  var root string
  var m covermap.Cache
  cachedir.Write(root, "last-green-map.json", m) -> runner.Kept().SaveLastGreen(root, m)
  cachedir.Read[covermap.Cache](root, "last-green-map.json") -> runner.Kept().LastGreen(root)
}
rm mapFile' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head; go build ./... && echo BUILD-OK; go vet ./internal/... && echo VET-OK
echo "map file named outside the adapter:"; grep -rn "last-green-map" internal cmd --include=*.go | grep -v "runport/cached" | cut -c1-130
echo "cachedir uses in production outside the adapter:"; grep -rn --include=*.go --exclude=*_test.go "cachedir\.[A-Z]" internal cmd | grep -v "^internal/cachedir\|^internal/runport/cached" | awk -F: '{print $1}' | sort | uniq -c
