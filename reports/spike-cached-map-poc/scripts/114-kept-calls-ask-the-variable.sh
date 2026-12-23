export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w/internal/check
rf 'ex . ../result ../refactor ../mutation {
  import "github.com/s0enke/todd/internal/runner"
  runner.Kept() -> Kept
}' > /w/.poc/114.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff' /w/.poc/114.out | head -20; echo "lines: $(wc -l < /w/.poc/114.out)"
cd /w; chown -R 1000:1000 internal; go build ./... && echo BUILD-OK
