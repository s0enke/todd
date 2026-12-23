export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf, one command per package: every use of the package's own variable asks base's
for p in check refactor result mutation; do
  cd /w/internal/$p
  rf 'ex . {
    import "github.com/s0enke/todd/internal/base"
    Kept -> base.Kept
  }' > /w/.poc/120-$p.out 2>&1; echo "$p rf rc=$? files=$(grep -c '^+++' /w/.poc/120-$p.out)"; grep -v '^[-+ @]\|^diff' /w/.poc/120-$p.out | head -5
done
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head -5; go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./internal/... 2>&1 | grep -vc '^#')"
for p in check refactor result mutation; do echo "$p own-variable uses left: $(grep -nE '[^.A-Za-z]Kept\b' internal/$p/*.go | grep -v 'kept.go\|//' | wc -l)"; done
