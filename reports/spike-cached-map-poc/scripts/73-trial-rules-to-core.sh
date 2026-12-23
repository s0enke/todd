export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# Trial: do the staleness rules and the tree scan move to a core package, leaving the adapter with the decorator and the stores?
cd internal/runport/cached
rf -diff 'mv Shaper declarer Scan StaleThrough StaleBy StaleWith staleIn unseenLines constUsers typeUsers convertedAt usersOf unseenChanged changes preLayout testFileChanges shapeChanges skeletonChanged linked kept imported Gone Fallback packagesIn ImportsChanged importsNew AffectedThrough AffectedWith outsideWhole set ranAny ranIn newPackage Moved answered answeredChanged removedOnly importsOf withoutImports grewOnly github.com/s0enke/todd/internal/stale' > /tmp/o.txt 2>&1; echo "rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /tmp/o.txt | head -40; echo "diff lines: $(wc -l < /tmp/o.txt)"; grep -c '^+++' /tmp/o.txt
