export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# read rf's source: when is a package "loaded"?
d=$(go env GOMODCACHE)/rsc.io/rf@v0.0.0-20260710193434-85dbf8d53aee
grep -rn -B12 -A3 "exists but not loaded" $d --include=*.go | cut -c1-200 | sed 's|.*85dbf8d53aee/||'
grep -n '"list"\|"-deps"\|"-test"\|go list\|"-e"' $d/refactor/*.go | sed 's|.*85dbf8d53aee/||' | head -20
