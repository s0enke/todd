export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf rewrites each call of the wiring function runner.UnitsMap to a question to the port.
for p in added check mutation refactor testedit weakened; do
  (cd internal/$p && rf 'ex {
  import "github.com/s0enke/todd/internal/runner"
  import "github.com/s0enke/todd/internal/runport"
  import "github.com/s0enke/todd/internal/vcs"
  import "github.com/s0enke/todd/internal/lang"
  var v vcs.VCS; var l lang.Language; var c runner.Config; var root string; var files map[string]string
  runner.UnitsMap(v, l, c, root, files) -> runport.UnitsMap(runner.Maps(v, l, c), root, files)
}') || echo "RF-FAILED $p"
done
chown -R 1000:1000 internal
go build ./... 2>&1 | head -20; go vet ./... 2>&1 | head -20
echo "left:"; gopls references internal/runner/run.go:$(grep -n '^func UnitsMap' internal/runner/run.go | cut -d: -f1):6 2>&1 | head -30
