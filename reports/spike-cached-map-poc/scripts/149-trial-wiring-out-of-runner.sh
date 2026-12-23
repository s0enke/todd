export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
sh /w/.poc/a2.sh -diff > /w/.poc/149.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/149.out | cut -c1-190 | head -60; echo "diff lines: $(wc -l < /w/.poc/149.out)"; grep '^+++' /w/.poc/149.out | sed 's|^+++ b/||' | awk -F/ '{print $1"/"$2"/"$3}' | sort | uniq -c
