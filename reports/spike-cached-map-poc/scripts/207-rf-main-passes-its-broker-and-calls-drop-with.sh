export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; goimports -h >/dev/null 2>&1; which goimports gopls rf | tr '\n' ' '; echo
gopls imports -w cmd/todd/configurator.go 2>&1 | head -3; gofmt -l cmd internal | head
go build ./... 2>&1 | head -5; echo BUILD-BEFORE-DONE
cd /w/cmd/todd
rf 'ex . {
  import "github.com/s0enke/todd/internal/base"
  base.MapsFor -> mapsBroker()
}' > /w/.poc/207-main.out 2>&1; echo "cmd/todd rf rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/207-main.out | head -5
for p in weakened check mutation added testedit refactor; do
  cd /w/internal/$p
  rf 'ex . {
    import "github.com/s0enke/todd/internal/base"
    import "github.com/s0enke/todd/internal/vcs"
    import "github.com/s0enke/todd/internal/lang"
    import "github.com/s0enke/todd/internal/runner"
    var b base.MapsBuilder
    var v vcs.VCS
    var l lang.Language
    var c runner.Config
    b.With(v).For(l, c) -> b.For(l, c)
  }' > /w/.poc/207-$p.out 2>&1; echo "$p rf rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/207-$p.out | head -5
done
cd /w; chown -R 1000:1000 internal cmd
gofmt -l internal cmd | head; go build ./... 2>&1 | head; echo BUILD-DONE; go vet ./... 2>&1 | head -20; echo VET-DONE
echo "With left: $(grep -rn --include=*.go '\.With(' internal cmd | grep -c 'For(')"; echo "base.MapsFor in cmd/todd: $(grep -rn 'base\.MapsFor' cmd/todd | wc -l)"; grep -rn "mapsBroker()" cmd/todd | wc -l
