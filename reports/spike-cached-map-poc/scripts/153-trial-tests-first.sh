export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diff-only: the 17 tests and their local helpers alone to the new package (a command that names tests only)
cd /w/internal/runner
m() { for n in "$@"; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
tests=$(tr '\n' ' ' < /w/.poc/wire-tests.txt)
rf -diff "mv $tests $(m casesToy consts coverPrinted echoUnits emptyOnTimeout failedMapRun loggedUnits mapRun setsToy typed) github.com/s0enke/todd/internal/runwire" > /w/.poc/153.out 2>&1; echo "rf rc=$?"
grep -v '^[-+ @]\|^diff\|^index' /w/.poc/153.out | cut -c1-190 | head -40; echo "diff lines: $(wc -l < /w/.poc/153.out)"; grep '^+++' /w/.poc/153.out | grep -v _test.go | head
