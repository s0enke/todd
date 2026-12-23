export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Trial: can gopls move the package under the port's directory by renaming its package clause to a path?
gopls rename -d internal/covcache/covcache.go:3:9 github.com/s0enke/todd/internal/runport/cached > /tmp/o.txt 2>&1; echo "path rc=$?"; head -5 /tmp/o.txt; echo "lines: $(wc -l < /tmp/o.txt)"
gopls rename -d internal/covcache/covcache.go:3:9 runport/cached > /tmp/o2.txt 2>&1; echo "relpath rc=$?"; head -5 /tmp/o2.txt
gopls rename -d internal/covcache/covcache.go:3:9 cached > /tmp/o3.txt 2>&1; echo "name rc=$?"; grep -c '^+++' /tmp/o3.txt; grep '^+++\|^rename' /tmp/o3.txt | head -8
