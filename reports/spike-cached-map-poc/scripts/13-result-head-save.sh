export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# The last save outside the layer: result.HeadMap's SaveHead. gopls extracts the one statement, rf names and moves it.
# The local variable there is named "cached", like the target package.
f=internal/result/result.go
L=$(grep -n -F '_ = covcache.SaveHead(root, cached)' $f | cut -d: -f1)
C=$(awk -v n=$L 'NR==n{print index($0, " //")}' $f)
gopls codeaction -kind=refactor.extract.function -exec -w "$f:$L:3-$L:$C" || exit 1
grep -n newFunction $f
cd internal/result && rf 'mv newFunction SaveHead
mv SaveHead github.com/s0enke/todd/internal/runport/cached' || exit 1
cd /w && chown -R 1000:1000 internal/runport && go build ./... && go vet ./internal/result ./internal/runport/... && echo OK
sed -n 44,58p $f; ls internal/runport/cached
