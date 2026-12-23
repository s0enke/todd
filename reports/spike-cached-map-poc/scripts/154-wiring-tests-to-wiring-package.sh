export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the 17 tests of the wired chain and their local helpers move to the wiring package first (they then call runner.CoverageMap etc.)
cd /w/internal/runner
m() { for n in "$@"; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
tests=$(tr '\n' ' ' < /w/.poc/wire-tests.txt)
rf "mv $tests $(m casesToy consts coverPrinted echoUnits emptyOnTimeout failedMapRun loggedUnits mapRun setsToy typed) github.com/s0enke/todd/internal/runwire" > /w/.poc/154.out 2>&1; echo "rf rc=$?"; head -5 /w/.poc/154.out
cd /w; chown -R 1000:1000 internal; go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./internal/runner/... ./internal/runwire/... 2>&1 | grep -vc '^#')"; go vet ./internal/runner/... ./internal/runwire/... 2>&1 | head -10
ls internal/runwire | wc -l; head -3 internal/runwire/$(ls internal/runwire | head -1); ls internal/runner/*_test.go | wc -l
for f in internal/runner/*.go; do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && echo "only a package line: $f"; done
