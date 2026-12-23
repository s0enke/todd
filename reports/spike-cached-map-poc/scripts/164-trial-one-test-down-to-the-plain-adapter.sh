export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# trial on one test (the timeout test): (1) rf: move it to the plain adapter as it is; (2) gopls: inline the old entry point's call chain in the test
cd /w/internal/runwire
echo "== 1. rf mv the test as it is (diff only)"; rf -diff "mv TestCoverageMapTimedOutIsProblem emptyOnTimeout emptyOnTimeout.ParseUnits emptyOnTimeout.Units github.com/s0enke/todd/internal/runport/plain" > /w/.poc/164a.out 2>&1; echo "rc=$?"; grep -v '^[-+ @]\|^diff\|^index' /w/.poc/164a.out | cut -c1-200 | head -8
cd /w
f=internal/runwire/maptimeout_test.go
inl() { # inline the first call of $1 in the test file
  ln=$(grep -n "$1(" $f | grep -v "^.*func " | head -1 | cut -d: -f1); [ -z "$ln" ] && { echo "no call of $1"; return 1; }
  col=$(sed -n "${ln}p" $f | awk -v n="$1(" '{print index($0,n)}')
  echo "== gopls inline $1 at $f:$ln:$col"; gopls codeaction -kind refactor.inline.call -exec -write $f:$ln:$col 2>&1 | tail -3; echo "rc=$?"
}
inl CoverageMap; inl CoverageRun; inl "Maps"; 
sed -n '/^func TestCoverageMapTimedOutIsProblem/,/^}/p' $f
chown -R 1000:1000 internal; go build ./... && go vet ./internal/runwire/ && echo VET-OK
