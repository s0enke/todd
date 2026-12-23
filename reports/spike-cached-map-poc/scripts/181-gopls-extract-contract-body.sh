export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
f=internal/testrun/cached/store_test.go
end=$(awk 'NR==88{print length($0)+1}' $f)
gopls codeaction -kind=refactor.extract.function -exec -w $f:20:4-88:$end; echo "gopls rc=$?"
chown 1000:1000 $f
grep -n "newFunction\|^func " $f | cut -c1-200
go vet ./internal/testrun/cached/ && echo VET-OK
