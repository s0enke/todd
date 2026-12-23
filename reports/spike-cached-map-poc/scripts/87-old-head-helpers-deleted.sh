export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf deletes the two head-map helpers of the adapter: no caller is left.
cd /w/internal/runport/cached
rf 'rm CopyHead HeadAsLatest' 2>&1 | head -20
cd /w; chown -R 1000:1000 internal
for f in internal/runport/cached/*.go; do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && echo "only a package line: $f"; done
gofmt -l internal cmd lang 2>/dev/null | head
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
