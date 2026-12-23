export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the four test helpers that tests on both sides of the move share are exported and moved to the kit package
cd /w/internal/runner
m() { old=$1; new=$2; echo $new; grep -hoE "^func \(([a-z_]+ )?\*?$old\) [A-Za-z_]+" *.go | sed -E "s/^func \(([a-z_]+ )?\*?$old\) /$new./"; }
items=$( (m askedUnits AskedUnits; m commanded Commanded) | sort -u | tr '\n' ' ')
rf "mv records Records
mv askedLines AskedLines
mv askedUnits AskedUnits
mv AskedUnits.asked AskedUnits.Asked
mv commanded Commanded
mv Commanded.argv Commanded.Argv
mv Records AskedLines $items ./runtest/kit.go
" > /w/.poc/142.out 2>&1; echo "rf rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/142.out | cut -c1-190 | head -30
cd /w; chown -R 1000:1000 internal
ls internal/runner/runtest 2>/dev/null; grep -n "^func\|^type" internal/runner/runtest/kit.go | cut -c1-120
go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./internal/runner/... 2>&1 | grep -vc '^#')"; go vet ./internal/runner/... 2>&1 | head -8
go list -f '{{join .Imports " "}}' ./internal/runner/runtest 2>/dev/null | tr ' ' '\n' | grep todd
echo "runtest. uses in runner tests: $(grep -c 'runtest\.' internal/runner/*_test.go | awk -F: '{s+=$2} END {print s}')"
