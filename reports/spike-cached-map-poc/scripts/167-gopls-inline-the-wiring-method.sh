export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; f=internal/runwire/maptimeout_test.go
ln=$(grep -n "}\.Map(runport\.MapQ" $f | head -1 | cut -d: -f1); col=$(sed -n "${ln}p" $f | awk '{print index($0,"}.Map(")+2}')
echo "== gopls inline wiredMaps.Map at $f:$ln:$col"; gopls codeaction -kind refactor.inline.call -exec -write $f:$ln:$col 2>&1 | tail -3; echo "rc=$?"
gopls imports -w $f; gopls format -w $f
sed -n '/^func TestCoverageMapTimedOutIsProblem/,/^}/p' $f
chown -R 1000:1000 internal; go vet ./internal/runwire/ && echo VET-OK
