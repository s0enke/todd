export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
[ -e internal/covermap/taken.go ] || git mv internal/covermap/covcache.go internal/covermap/taken.go
[ -e internal/staleness/stale.go ] || git mv internal/staleness/covcache.go internal/staleness/stale.go
[ -e internal/staleness/stale_test.go ] || git mv internal/staleness/covcache_test.go internal/staleness/stale_test.go
git ls-files internal | grep -i cache | grep -v "^internal/testrun/cached/\|^internal/cachedir/"
