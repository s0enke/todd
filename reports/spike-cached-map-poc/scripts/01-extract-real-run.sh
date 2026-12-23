export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls extracts the tool run and parse out of CoverageRun; rf names it.
f=internal/runner/run.go
L1=$(grep -n -F '	a := l.Units(c.TestTimeout, once(only))' $f | cut -d: -f1)
L2=$(grep -n -F '	cov, perr := l.ParseUnits(stdout)' $f | cut -d: -f1)
C2=$(awk -v n=$L2 'NR==n{print length($0)+1}' $f)
gopls codeaction -kind=refactor.extract.function -exec -w "$f:$L1:2-$L2:$C2" || exit 1
cd internal/runner && rf 'mv newFunction CoverageUnits' || exit 1
cd /w && go build ./... && go vet ./internal/runner && echo OK
