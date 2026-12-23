export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go list -deps -test ./internal/lang/golang/passone | grep s0enke/todd | sed 's|github.com/s0enke/todd/||; s| .*||' | sort -u > /tmp/deps.txt
echo "passone deps that the spike changed:"; grep -Fx -f /w/.poc/changed-dirs.txt /tmp/deps.txt || echo "(none)"
go test -count=1 -run 'TestPassOneCPULimit$' ./internal/lang/golang/passone 2>&1 | tail -4
