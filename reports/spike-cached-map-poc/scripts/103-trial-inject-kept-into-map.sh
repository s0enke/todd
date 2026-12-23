export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# trial (diff only): rf inject hands Kept to Map as a parameter
cd /w/internal/base
rf -diff 'inject Kept Map' > /w/.poc/103.diff 2>&1; echo "rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/103.diff | head -20
echo "files: $(grep -c '^+++' /w/.poc/103.diff)"; grep '^+++' /w/.poc/103.diff | sed 's|+++ new/||' | xargs -n1 dirname | sort | uniq -c
grep -h "^+.*Map(" /w/.poc/103.diff | sed 's/^+\s*//' | cut -c1-110 | sort | uniq -c | sort -rn | head -30
