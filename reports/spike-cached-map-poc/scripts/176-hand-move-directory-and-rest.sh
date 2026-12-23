export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
# gopls rewrote clauses and most imports but did not move the directory: finish by hand.
git mv internal/runport internal/testrun
grep -rl 'internal/runport' --include=*.go . | xargs sed -i 's#internal/runport#internal/testrun#g'
sed -i 's#^// Package runport #// Package testrun #' internal/testrun/maps.go
sed -i 's#internal/runport#internal/testrun#g; s#runport/cached#testrun/cached#g; s#runport/fake#testrun/fake#g' .golangci.yml
echo "left in go: $(grep -rnw 'runport' --include=*.go . | wc -l)"; grep -rnw 'runport' --include=*.go . | cut -c1-140
echo "left in lint config: $(grep -c runport .golangci.yml)"
