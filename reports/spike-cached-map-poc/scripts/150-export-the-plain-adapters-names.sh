export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the names the wiring needs from the plain adapter and the outcome store are exported, in place
cd /w/internal/runner
rf "mv putResults PutResults
mv plainMaps PlainMaps
mv PlainMaps.l PlainMaps.L
mv PlainMaps.c PlainMaps.C
mv PlainMaps.copies PlainMaps.Copies
mv passesStored PassesStored
mv PassesStored.inner PassesStored.Inner
mv PassesStored.vcs PassesStored.VCS
mv PassesStored.c PassesStored.C
mv copies Copies
mv Copies.vcs Copies.VCS
mv Copies.l Copies.L
mv Copies.of Copies.Of
mv Copies.remove Copies.Remove
" > /w/.poc/150.out 2>&1; echo "rf rc=$?"; head -5 /w/.poc/150.out
cd /w; chown -R 1000:1000 internal; rm -f internal/runner/kit.go
go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./internal/runner/... 2>&1 | grep -vc '^#')"
cd /w/internal/runner
m() { for n in "$@"; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
tests=$(tr '\n' ' ' < /w/.poc/wire-tests.txt)
echo "--- trial A: wiring and old forms only"; rf -diff "mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap github.com/s0enke/todd/internal/runwire" > /w/.poc/150a.out 2>&1; echo "rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/150a.out | cut -c1-150 | head -6
echo "--- trial B: with tests and helpers"; rf -diff "mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap $tests $(m casesToy consts coverPrinted echoUnits emptyOnTimeout failedMapRun loggedUnits mapRun setsToy typed) github.com/s0enke/todd/internal/runwire" > /w/.poc/150b.out 2>&1; echo "rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/150b.out | cut -c1-170 | head -40
