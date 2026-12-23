export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; golangci-lint run ./... 2>&1 | tail -12
