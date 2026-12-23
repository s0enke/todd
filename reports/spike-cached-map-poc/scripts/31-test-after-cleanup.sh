export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
echo "deps of passone that the spike changed:"
go list -deps -test ./internal/lang/golang/passone | grep -E "internal/(runport|runner|covcache|check|result|refactor|added|mutation|testedit|weakened)$"
echo "(end deps)"
go build ./... && echo BUILD-OK; go vet ./internal/runport/... ./internal/runner && echo VET-OK
go test -count=1 ./internal/runport/... 2>&1 | tail -4
