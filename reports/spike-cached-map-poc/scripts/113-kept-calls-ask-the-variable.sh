export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the four other core packages ask their package variable, not the wiring (production and tests)
cd /w/internal/check
rf 'ex . ../result ../refactor ../mutation {
  import "github.com/s0enke/todd/internal/runner"
  runner.Kept() -> Kept
}' 2>&1 | head
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head; go build ./... && echo BUILD-OK; go vet ./internal/... && echo VET-OK
echo "runner.Kept() left: prod $(grep -rn --include=*.go --exclude=*_test.go 'runner\.Kept()' internal cmd | grep -v 'internal/runner/\|/kept.go' | wc -l), tests $(grep -rn --include=*_test.go 'runner\.Kept()' internal | grep -v internal/runner/ | wc -l)"
grep -rhoE --include=*_test.go '\b[a-z]+\.Kept\.[A-Za-z]+|\bKept\.[A-Za-z]+' internal | sort | uniq -c | sort -rn | head -8
