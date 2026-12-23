export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls renames the local that would shadow the new package name, then moves the package under the port's directory by renaming its package clause to a path.
gopls rename -w internal/result/result.go:51:5 keptMap 2>&1 | tail -3
for i in 1 2 3 4 5 6; do
  gopls rename -d internal/covcache/covcache.go:3:9 github.com/s0enke/todd/internal/runport/cached > /tmp/o.txt 2>&1 && break
  cat /tmp/o.txt | head -4; break
done
echo "trial lines: $(wc -l < /tmp/o.txt)"
gopls rename -w internal/covcache/covcache.go:3:9 github.com/s0enke/todd/internal/runport/cached 2>&1 | tail -5; echo "move rc=$?"
chown -R 1000:1000 internal cmd
ls internal/runport internal/covcache 2>&1 | head -30
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
