export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; f=internal/runport/maps.go
ln=$(grep -n "^package runport" $f | cut -d: -f1); echo "== gopls rename $f:$ln:9 testrun"
gopls rename -w $f:$ln:9 testrun 2>&1 | tail -4; echo "rc=$?"
ls internal | tr '\n' ' '; echo; ls internal/testrun internal/runport 2>&1 | head -12
chown -R 1000:1000 internal cmd *.go 2>/dev/null
go build ./... 2>&1 | head -8; echo "build rc=$?"
echo "files still naming internal/runport: $(grep -rl 'internal/runport' --include=*.go . | wc -l)"; echo "identifier runport left: $(grep -rnw 'runport' --include=*.go . | wc -l)"
