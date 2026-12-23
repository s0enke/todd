export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd internal/covcache
rf -diff 'mv Tree Cache TestFile FileHash NewOnlyAdds github.com/s0enke/todd/internal/covermap' > /tmp/o.txt 2>&1; echo "rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | head -40; echo "diff lines: $(wc -l < /tmp/o.txt)"
