export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# The core must not import the adapter: the head-map functions of steps 12c and 13 leave cached.
# gopls inlines the SaveHead wrapper back at its one call; rf removes it and moves the two others to the store's package.
f=internal/result/result.go
L=$(grep -n -F 'cachedpkg.SaveHead(root, cached)' $f | cut -d: -f1)
C=$(awk -v n=$L 'NR==n{print index($0, "SaveHead")}' $f)
gopls codeaction -kind=refactor.inline.call -exec -w "$f:$L:$C" || exit 1
gopls imports -w $f
(cd internal/runport/cached && rf 'rm SaveHead
mv CopyHead HeadAsLatest github.com/s0enke/todd/internal/covcache') || exit 1
chown -R 1000:1000 internal
sed -n "$((L-1)),$((L+1))p" $f; ls internal/runport/cached; git status --short internal/covcache
go build ./... 2>&1 | head; go vet ./internal/check ./internal/result ./internal/covcache ./internal/runport/... 2>&1 | head -5
echo "importers of cached:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep ": .*runport/cached" | cut -d: -f1
echo "importers of runport:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep ": .*internal/runport\( \|$\)" | cut -d: -f1
