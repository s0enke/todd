export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; go test -count=1 -run 'TestPassOneCPULimit$' ./internal/lang/golang/passone/ 2>&1 | tail -8
