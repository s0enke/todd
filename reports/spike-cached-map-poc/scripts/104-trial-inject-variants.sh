export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# trials (diff only): rf inject from a caller of Map, and with the tests left out
cd /w/internal/base
for target in "Kept Removed" "Kept Map Removed" "Kept Recorded"; do
  echo "== inject $target"; rf -diff "inject $target" > /w/.poc/104.diff 2>&1; echo "rc=$? lines=$(wc -l < /w/.poc/104.diff)"
  grep -v '^[-+ @]\|^diff\|^index' /w/.poc/104.diff | head -8
  grep -h "^+.*func \|^+.*Map(\|^+.*Recorded(\|^+.*Removed(" /w/.poc/104.diff | sed 's/^+\s*//' | cut -c1-140 | sort | uniq -c | sort -rn | head -12
done
