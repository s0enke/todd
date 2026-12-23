export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# diagnostic only: a copy of rf that prints why a snapshot was reset; diff-only, nothing written
cp -r /go/pkg/mod/rsc.io/rf@v0.0.0-20260710193434-85dbf8d53aee /tmp/rfdiag && chmod -R u+w /tmp/rfdiag && cd /tmp/rfdiag
sed -i 's|\t\t\t\tresetErrs.Add(err)|\t\t\t\tresetErrs.Add(err); fmt.Fprintf(os.Stderr, "RESET snapshot %d of %d: %v\\n", resets, len(snaps), err)|' rf.go
grep -c "RESET snapshot" rf.go
GOFLAGS=-mod=mod go build -o /tmp/rfdiag/rfd . 2>&1 | tail -5
cd /w/internal/runner
m() { for n in "$@"; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
tests=$(tr '\n' ' ' < /w/.poc/wire-tests.txt)
/tmp/rfdiag/rfd -diff "mv Maps wiredMaps wiredMaps.Map Kept CoverageRun CoverageMap UnitsMap $tests $(m casesToy consts coverPrinted echoUnits emptyOnTimeout failedMapRun loggedUnits mapRun setsToy typed) github.com/s0enke/todd/internal/runwire" 2>&1 | grep -E "RESET|^rf:" | cut -c1-400 | head -20
