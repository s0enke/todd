export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf exports the second shared helper, then moves the kept map's data types and the two core rules to covermap.
cd internal/covcache
rf 'mv identity DeclIdentity' > /tmp/o1.txt 2>&1; echo "export rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /tmp/o1.txt | head
rf 'mv Tree Cache TestFile FileHash NewOnlyAdds AddedOnly DeclIdentity github.com/s0enke/todd/internal/covermap' > /tmp/o.txt 2>&1; echo "move rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | grep -v "covcache\.[A-Za-z.]* -> covermap\.\(Tree\|Cache\|TestFile\)" | head -30
cd /w; chown -R 1000:1000 internal cmd
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
echo "covermap imports: $(go list -f '{{join .Imports " "}}' ./internal/covermap | tr ' ' '\n' | grep todd | tr '\n' ' ')"
