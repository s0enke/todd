export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
gofmt -l internal/runport internal/covcache/store.go internal/covcache/store_test.go internal/runner/mapsport.go
gofmt -w internal/runport/cached/maps.go
go build ./... && echo BUILD-OK; go vet ./internal/runport/... ./internal/covcache ./internal/runner && echo VET-OK
chown -R 1000:1000 internal
echo "files the cached package's unit tests may touch (imports of the test files):"
grep -n "XDG_CACHE_HOME\|TempDir\|covcache.Files\|covcache.Save\|covcache.Load" internal/runport/cached/*_test.go
