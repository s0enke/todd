export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > golangci-all.tmp.yml
golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 ./...; echo "depguard rc=$?"
rm -f golangci-all.tmp.yml
