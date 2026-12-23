export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
mkdir -p internal/runner/runtest
printf '// Package runtest is the test kit of the runs: fake languages on toy and\n// readers of what a run logged.\npackage runtest\n' > internal/runner/runtest/kit.go
