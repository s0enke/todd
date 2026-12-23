export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; export GOFLAGS=-buildvcs=false
go list -deps -test ./internal/lang/golang/passone | grep s0enke/todd | sed 's|github.com/s0enke/todd/||; s| .*||' | sort -u > /tmp/deps.txt
echo "passone deps: $(wc -l < /tmp/deps.txt); of them changed by the spike:"; grep -Fx -f /w/.poc/changed-dirs.txt /tmp/deps.txt || echo "(none)"
