export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: base asks its package variable for the port, not the wiring
cd /w/internal/base
rf 'ex . {
  import "github.com/s0enke/todd/internal/runner"
  runner.Kept() -> Kept
}' 2>&1 | head
cd /w; chown -R 1000:1000 internal; go build ./... && echo BUILD-OK
