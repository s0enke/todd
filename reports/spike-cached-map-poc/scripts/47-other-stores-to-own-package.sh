export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf moves the files of the cache directory that are not the map store (generic read/write, the killers) to internal/cachedir.
cd internal/covcache
rf 'mv file File
mv File Path Drop Remove Read Write LoadKillers SaveKillers github.com/s0enke/todd/internal/cachedir' 2>&1 | head -30
cd /w; chown -R 1000:1000 internal
gofmt -l internal cmd | grep -v "lang/golang/mutation.go\|standing/main.go\|lang/lang.go"
go build ./... && echo BUILD-OK; go vet ./... 2>&1 | head -10; echo VET-DONE
ls internal/cachedir; echo "cachedir imports: $(go list -f '{{join .Imports " "}}' ./internal/cachedir)"
echo "covcache tests naming cachedir:"; for f in $(grep -l 'internal/cachedir"' internal/covcache/*_test.go); do echo "$f: $(grep -oE '^func Test[A-Za-z0-9_]+' $f | sed 's/func //' | tr '\n' ' ') | uses: $(grep -oE 'cachedir\.[A-Za-z]+' $f | sort -u | tr '\n' ' ')"; done
