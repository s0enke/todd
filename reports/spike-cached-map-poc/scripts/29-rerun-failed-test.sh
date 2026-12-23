export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
echo "deps of passone that the spike changed:"
go list -deps -test ./internal/lang/golang/passone | grep -E "internal/(runport|runner|covcache|check|result|refactor|added|mutation|testedit|weakened)$"
echo "(end deps)"
go test -count=1 -run 'TestPassOneCPULimit' ./internal/lang/golang/passone 2>&1 | tail -8
