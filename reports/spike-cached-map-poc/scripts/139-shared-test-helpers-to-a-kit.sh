export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the four test helpers that tests on both sides of the move share are exported and moved to a kit package
cd /w/internal/runner
m() { for n in "$@"; do echo $n; grep -hoE "^func \(([a-z_]+ )?\*?$n\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$n\) /$n./"; done | sort -u | tr '\n' ' '; }
rf "mv records Records
mv askedLines AskedLines
mv askedUnits AskedUnits
mv AskedUnits.asked AskedUnits.Asked
mv commanded Commanded
mv Commanded.argv Commanded.Argv
mv Records AskedLines $(m AskedUnits Commanded) github.com/s0enke/todd/internal/runner/runtest/kit.go
" > /w/.poc/139.out 2>&1; echo "rf rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/139.out | cut -c1-190 | head -30
cd /w; chown -R 1000:1000 internal
ls internal/runner/runtest 2>/dev/null; head -20 internal/runner/runtest/kit.go 2>/dev/null
go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./internal/runner/... 2>&1 | grep -vc '^#')"; go vet ./internal/runner/... 2>&1 | head -8
go list -f '{{join .Imports " "}}' ./internal/runner/runtest 2>/dev/null | tr ' ' '\n' | grep todd
