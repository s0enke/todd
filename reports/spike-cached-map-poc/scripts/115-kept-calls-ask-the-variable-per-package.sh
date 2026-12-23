export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf, one command per package: the name on the right is resolved in the package the command runs in
for p in check result refactor mutation; do
  cd /w/internal/$p
  rf 'ex . {
    import "github.com/s0enke/todd/internal/runner"
    runner.Kept() -> Kept
  }' > /w/.poc/115-$p.out 2>&1; echo "$p rf rc=$?"; grep -v '^[-+ @]\|^diff' /w/.poc/115-$p.out | head -5
done
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head; go build ./... && echo BUILD-OK; go vet ./internal/... && echo VET-OK
echo "runner.Kept() left: prod $(grep -rn --include=*.go --exclude=*_test.go 'runner\.Kept()' internal cmd | grep -v 'internal/runner/\|/kept.go' | wc -l), tests $(grep -rn --include=*_test.go 'runner\.Kept()' internal | grep -v internal/runner/ | wc -l)"
grep -rhoE --include=*_test.go '\b[a-z]+\.Kept\.[A-Za-z]+|\bKept\.[A-Za-z]+' internal | sed 's/\.[A-Za-z]*$//' | sort | uniq -c | sort -rn | head -8
