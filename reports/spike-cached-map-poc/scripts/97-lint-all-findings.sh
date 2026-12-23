export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# every depguard finding of the tree, not only new ones: the config without the new-from-merge-base line
grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > .poc/golangci-all.yml
golangci-lint version
golangci-lint run -c .poc/golangci-all.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 --output.json.path .poc/97.json --output.text.path /dev/null ./...; echo "rc=$?"
