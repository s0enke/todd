export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 ./...; echo "depguard rc=$?"
rm -f golangci-all.tmp.yml
