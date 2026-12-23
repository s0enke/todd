export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
f=internal/covermap/covcache.go
l=$(grep -n "^type Cache struct" $f | cut -d: -f1)
gopls rename -w $f:$l:6 Taken; echo "gopls type rc=$?"
l=$(grep -n "^type Taken struct" $f | cut -d: -f1); sed -n "$((l+1))p" $f
gopls rename -w $f:$((l+1)):2 Of; echo "gopls field rc=$?"
chown -R 1000:1000 internal cmd *.go 2>/dev/null
sed -n "$((l-2)),$((l+7))p" $f
gofmt -l internal cmd *.go | wc -l; go build ./... && echo BUILD-OK; go vet ./... 2>&1 | tail -5; echo VET-DONE
echo "covermap.Cache left: $(grep -rn 'covermap\.Cache\b' --include=*.go . | wc -l); Taken uses: $(grep -rhoE 'covermap\.Taken\b' --include=*.go . | wc -l)"
git -c safe.directory=/w diff --stat | tail -1
