export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go test -count=1 -run 'TestPassOneCPULimit$' ./internal/lang/golang/passone 2>&1 | tail -4
go test -count=3 -run 'TestRanRecordsTheUnitsCPUTime$' ./internal/lang/golang/units 2>&1 | tail -6
