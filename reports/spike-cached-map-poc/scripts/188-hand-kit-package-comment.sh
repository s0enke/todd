export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
sed -i '1s#.*#// Package testruntest holds the in-memory adapters of the test run ports and\n// their contracts, for tests (the form of vcs/vcstest).#' internal/testrun/testruntest/maps.go
head -4 internal/testrun/testruntest/maps.go; gofmt -l internal/testrun 2>/dev/null
