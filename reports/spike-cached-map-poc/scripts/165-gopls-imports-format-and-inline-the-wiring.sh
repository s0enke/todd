export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls: tidy the file the three inlines left (unused import, layout), then try to inline the wiring's Map method too
cd /w; f=internal/runwire/maptimeout_test.go
gopls imports -w $f; echo "imports rc=$?"; gopls format -w $f; echo "format rc=$?"
chown -R 1000:1000 internal; go vet ./internal/runwire/ && echo VET-OK-AFTER-TIDY
ln=$(grep -n ")\.Map(runport\.MapQ" $f | head -1 | cut -d: -f1); col=$(sed -n "${ln}p" $f | awk '{print index($0,").Map(")+2}')
echo "== gopls inline wiredMaps.Map at $f:$ln:$col"; gopls codeaction -kind refactor.inline.call -exec -diff $f:$ln:$col > /w/.poc/165.diff 2>&1; echo "rc=$?"; head -40 /w/.poc/165.diff | cut -c1-220
