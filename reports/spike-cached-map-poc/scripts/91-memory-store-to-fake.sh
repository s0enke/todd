export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf exports the nearest rule to the core and moves the in-memory store beside the other in-memory adapter.
cd /w/internal/runport/cached
rf 'mv differing Differing
mv Differing github.com/s0enke/todd/internal/covermap
mv Memory Memory.Nearest Memory.Save Memory.Latest Memory.Head Memory.SaveHead github.com/s0enke/todd/internal/runport/fake
' 2>&1 | head -30
cd /w/internal/runport/fake && rf 'mv Memory KeptMaps' 2>&1 | head -20
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head; go build ./... && echo BUILD-OK; go vet ./internal/runport/... ./internal/covermap ./internal/runner && echo VET-OK
ls internal/runport/fake; grep -rn "fake\.KeptMaps\|Memory" internal --include=*.go | cut -c1-110 | head -20
for f in internal/runport/cached/*.go internal/runport/fake/*.go; do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && echo "only a package line: $f"; done
