export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf moves the tests of the moved cache-directory functions after them; TestDrop stays (it drops a saved map).
cd internal/covcache
rf 'mv TestPathIsWhereTheCacheKeepsAFile TestRemove TestSaveCannotCreate TestSaveLoadKillers TestLoadKillersCorrupt github.com/s0enke/todd/internal/cachedir' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
go build ./... && echo BUILD-OK; go vet ./internal/covcache ./internal/cachedir && echo VET-OK
ls internal/cachedir | tr '\n' ' '; echo; echo "cachedir test imports: $(go list -f '{{join .TestImports " "}}' ./internal/cachedir)"
echo "empty files:"; for f in internal/covcache/*.go; do [ "$(grep -c -v '^\s*$\|^//\|^package' $f)" = 0 ] && echo $f; done
