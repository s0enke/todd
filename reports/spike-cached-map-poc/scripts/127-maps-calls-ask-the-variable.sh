export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf, one command per package: every call of the wiring's builder asks base's variable
for p in added check mutation refactor testedit weakened; do
  cd /w/internal/$p
  rf 'ex . {
    import "github.com/s0enke/todd/internal/runner"
    import "github.com/s0enke/todd/internal/base"
    runner.Maps -> base.MapsFor
  }' > /w/.poc/127-$p.out 2>&1; echo "$p rf rc=$? files=$(grep -c '^+++' /w/.poc/127-$p.out)"; grep -v '^[-+ @]\|^diff' /w/.poc/127-$p.out | head -5
done
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head -5; go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./... 2>&1 | grep -vc '^#')"
echo "runner.Maps( left: prod $(grep -rn --include=*.go --exclude=*_test.go 'runner\.Maps\b' internal cmd | grep -v 'internal/runner/\|base/kept.go' | wc -l), tests $(grep -rn --include=*_test.go 'runner\.Maps\b' . | grep -v internal/runner/ | wc -l)"
echo "base.MapsFor uses: prod $(grep -rn --include=*.go --exclude=*_test.go 'base\.MapsFor' internal cmd | wc -l), tests $(grep -rn --include=*_test.go 'base\.MapsFor' . | wc -l)"
