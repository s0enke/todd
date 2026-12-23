export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go test -count=1 -run 'TestRerunBySetByMatchesTheWrapper' ./internal/lang/golang/contract/passonererun 2>&1 | tail -4
go test -count=1 -run 'TestPassOneCPULimit' ./internal/lang/golang/passone 2>&1 | tail -4
