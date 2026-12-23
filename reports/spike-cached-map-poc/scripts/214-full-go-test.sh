export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; go test -count=1 ./... > /w/.poc/214-full.txt 2>&1; echo "go test rc=$?"
grep -c "^ok" /w/.poc/214-full.txt; grep -E "^(FAIL|--- FAIL|panic)" /w/.poc/214-full.txt | head -20
