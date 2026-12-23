export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Trial (diff only): the same move with the helpers rf named, without NewOnlyAdds.
cd internal/covcache
rf -diff 'mv RanBy Reaching Covering Green FirstFailed Unrun Plan PlanAgainst CoveringTests RanLines Kept PackageOf ranLine unitIndex unitIndex.covering unitIndex.called unitIndex.of indexOf github.com/s0enke/todd/internal/covermap' > /tmp/d.txt 2>&1
echo "rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /tmp/d.txt | head -60; echo "diff lines: $(wc -l < /tmp/d.txt)"
grep '^+++' /tmp/d.txt | head -40
