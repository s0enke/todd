export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
grep -v "new-from-merge-base" .golangci.yml | grep -v "^issues:" > golangci-all.tmp.yml
echo "== depguard, every finding:"; golangci-lint run -c golangci-all.tmp.yml --enable-only depguard --max-issues-per-linter 0 --max-same-issues 0 ./...; echo "rc=$?"
rm -f golangci-all.tmp.yml
echo "== the repo's own lint run (all linters, new findings since origin/main):"; golangci-lint run ./... 2>&1 | tail -25; echo "rc=$?"
