export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w; echo "variants of runner in test builds:"; go list -e -test -deps -f '{{.ImportPath}}' ./... 2>/dev/null | grep "internal/runner \[" | sort -u
echo "same question on the tree before the kit step (392a736055):"; mkdir -p /tmp/old && git archive 392a736055 | tar -x -C /tmp/old && cd /tmp/old && go list -e -test -deps -f '{{.ImportPath}}' ./... 2>/dev/null | grep "internal/runner \[" | sort -u
