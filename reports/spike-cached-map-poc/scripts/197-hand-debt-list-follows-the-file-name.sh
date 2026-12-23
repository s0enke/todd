export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
sed -i 's#internal/staleness/covcache.go#internal/staleness/stale.go#' .golangci.yml; grep -n "staleness/stale.go" .golangci.yml
