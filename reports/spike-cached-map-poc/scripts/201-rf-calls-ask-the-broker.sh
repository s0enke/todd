export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf ex, one command per package: mapsfor(vcs, l, c) -> mapsfor.With(vcs).For(l, c)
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
    b(v, l, c) -> b.With(v).For(l, c)
  }' > /w/.poc/201-$p.out 2>&1; echo "$p rf rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/201-$p.out | head -5
done
cd /w; chown -R 1000:1000 internal
gofmt -l internal cmd | head; go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
echo "direct calls left: $(grep -rnE --include=*.go 'mapsfor\(' internal cmd | wc -l); broker calls: $(grep -rnE --include=*.go 'mapsfor\.With\(vcs\)\.For\(' internal cmd | wc -l)"
