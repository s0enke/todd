export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Trial (diff only): the questions the core asks of a map leave covcache for a new core package.
cd internal/covcache
rf -diff 'mv RanBy Reaching Covering Green FirstFailed Unrun Plan PlanAgainst CoveringTests RanLines Kept PackageOf NewOnlyAdds github.com/s0enke/todd/internal/covermap' > /tmp/d.txt 2>&1
echo "rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /tmp/d.txt | head -60; echo "diff lines: $(wc -l < /tmp/d.txt)"
