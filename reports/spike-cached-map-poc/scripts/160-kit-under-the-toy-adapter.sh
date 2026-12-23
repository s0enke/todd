export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf: the kit of toy-based test doubles moves under the toy adapter, where the existing 'wiring' rule allows a non-test file to import toy
cd /w/internal/runner/runtest
rf "mv Records AskedLines AskedUnits AskedUnits.Fingerprint AskedUnits.UnitsCommand Commanded Commanded.Fingerprint Commanded.FirstFailureCommand Commanded.TestCommand Commanded.UnitsCommand github.com/s0enke/todd/internal/lang/toy/toytest" > /w/.poc/160.out 2>&1; echo "rf rc=$?"; head -6 /w/.poc/160.out | cut -c1-200
cd /w; chown -R 1000:1000 internal; ls internal/runner/runtest internal/lang/toy/toytest 2>&1
for f in internal/runner/runtest/*.go; do [ "$(grep -cvE '^\s*$|^package |^//' "$f")" = 0 ] && rm "$f" && echo "removed empty $f"; done; rmdir internal/runner/runtest 2>/dev/null
go build ./... && echo BUILD-OK; echo "vet lines: $(go vet ./... 2>&1 | grep -vc '^#')"
echo "toytest uses: $(grep -rhoE --include=*.go 'toytest\.[A-Z][A-Za-z]+' internal | wc -l) in $(grep -rlE --include=*.go 'toytest\.[A-Z]' internal | xargs -n1 dirname | sort -u | tr '\n' ' ')"
