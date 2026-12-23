export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls hoists the adapter out of the question, then extracts the part of passTwo that only needs the port; rf and gopls name it.
f=internal/refactor/lastgreen.go
L=$(grep -n -F 'now, _ := runport.UnitsMap(runner.Maps(vcs, l, c), root, after)' $f | cut -d: -f1)
S=$(awk -v n=$L 'NR==n{print index($0, "runner.Maps(")}' $f)
E=$(awk -v n=$L 'NR==n{print index($0, ", root, after)")}' $f)
gopls codeaction -kind=refactor.extract.variable -exec -w "$f:$L:$S-$L:$E" || exit 1
sed -n "$L,$((L+1))p" $f
A=$(grep -n -F 'now, _ := runport.UnitsMap(' $f | cut -d: -f1)
B=$(grep -n -F 'now.Units = passing' $f | cut -d: -f1)
gopls codeaction -kind=refactor.extract.function -exec -w "$f:$A:2-$B:$(awk -v n=$B 'NR==n{print length($0)+1}' $f)" || exit 1
(cd internal/refactor && rf 'mv newFunction passingNow') || exit 1
chown -R 1000:1000 internal
P=$(grep -n '^func passingNow' $f | cut -d: -f1)
C=$(awk -v n=$P 'NR==n{print index($0, "(")+1}' $f)
gopls rename -w "$f:$P:$C" maps || echo RENAME-PARAM-FAILED
V=$(grep -n -F ':= runner.Maps(vcs, l, c)' $f | cut -d: -f1)
gopls rename -w "$f:$V:2" maps || echo RENAME-VAR-FAILED
gofmt -l internal/refactor
sed -n '/^func passTwo/,/^}/p;/^func passingNow/,/^}/p' $f
go build ./... 2>&1 | head; go vet ./internal/refactor 2>&1 | head
