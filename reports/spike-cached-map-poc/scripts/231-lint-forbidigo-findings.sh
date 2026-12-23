export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > golangci-all.tmp.yml
golangci-lint config verify -c golangci-all.tmp.yml; echo "verify rc=$?"
golangci-lint run -c golangci-all.tmp.yml --enable-only forbidigo --max-issues-per-linter 0 --max-same-issues 0 --output.json.path .poc/231.json --output.text.path /dev/null ./...; echo "forbidigo rc=$?"
rm -f golangci-all.tmp.yml
