export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
gopls rename -w internal/testrun/fake/maps.go:2:9 testruntest; echo "gopls rc=$?"
chown -R 1000:1000 internal cmd *.go 2>/dev/null
ls internal/testrun; grep -h "^package" internal/testrun/fake/*.go 2>/dev/null | sort | uniq -c
echo "imports still testrun/fake: $(grep -rl 'internal/testrun/fake' --include=*.go . | wc -l)"; echo "imports testruntest: $(grep -rl 'internal/testrun/testruntest' --include=*.go . | wc -l)"
echo "qualifier fake. left: $(grep -rnE '\bfake\.(Maps|KeptMaps)' --include=*.go . | wc -l)"
