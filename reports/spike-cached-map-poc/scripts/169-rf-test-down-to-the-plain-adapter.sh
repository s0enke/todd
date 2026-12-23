export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; f=internal/runwire/maptimeout_test.go; gopls imports -w $f; gopls format -w $f
cd /w/internal/runwire
rf "mv TestCoverageMapTimedOutIsProblem emptyOnTimeout emptyOnTimeout.ParseUnits emptyOnTimeout.Units github.com/s0enke/todd/internal/runport/plain"; echo "rf rc=$?"
cd /w; chown -R 1000:1000 internal
[ "$(grep -cvE '^\s*$|^package |^//' internal/runwire/maptimeout_test.go)" = 0 ] && rm internal/runwire/maptimeout_test.go && echo "removed the emptied source file"
ls internal/runport/plain; go build ./... && go vet ./internal/runwire/ ./internal/runport/... && echo VET-OK
sed -n '1,40p' internal/runport/plain/*_test.go
