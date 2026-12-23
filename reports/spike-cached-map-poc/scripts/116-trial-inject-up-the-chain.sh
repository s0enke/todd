export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
d=$(go list -m -f '{{.Dir}}' rsc.io/rf 2>/dev/null); ls $(go env GOMODCACHE)/rsc.io/ 2>/dev/null | head -3
f=$(ls -d $(go env GOMODCACHE)/rsc.io/rf@*/refactor/inject.go 2>/dev/null | head -1); echo "src: $f"; [ -n "$f" ] && sed -n 1,60p $f | grep -n "^//" | cut -c1-160 | head -40
t() { echo "--- ($1) $2"; (cd /w/internal/$1 && rf -diff "$2" > /w/.poc/116.out 2>&1; echo "rc=$? difflines=$(wc -l < /w/.poc/116.out) files=$(grep -c '^+++' /w/.poc/116.out)"; grep -v '^[-+ @]\|^diff' /w/.poc/116.out | head -4; grep '^+func' /w/.poc/116.out | cut -c1-150 | head -8); }
t check 'inject Kept Check'
t check 'inject Kept Check CheckTreeOf CheckTree'
t check 'inject base.Kept Check'
t base  'inject Kept check.Check'
