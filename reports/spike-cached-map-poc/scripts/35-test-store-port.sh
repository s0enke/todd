export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
go test -count=1 -v ./internal/runport/cached 2>&1 | grep -E "^(--- |ok|FAIL|PASS)" 
go test -count=1 -run 'TestMapStoresAnswerAlike|TestMapSet' -v ./internal/covcache 2>&1 | grep -E "^\s*(--- |ok|FAIL)"
go test -count=1 ./internal/covcache ./internal/runner 2>&1 | tail -5
