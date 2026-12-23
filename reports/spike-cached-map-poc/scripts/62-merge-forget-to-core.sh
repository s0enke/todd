export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf moves the two pure map operations the core uses to covermap.
cd internal/covcache
rf 'mv Merge Forget github.com/s0enke/todd/internal/covermap' > /tmp/o.txt 2>&1; echo "move rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | head -30
cd /w; chown -R 1000:1000 internal cmd
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
