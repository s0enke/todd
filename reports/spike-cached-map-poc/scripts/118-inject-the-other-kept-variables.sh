export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf inject, run in check: the other packages' port variables are handed down from the same entry functions
cd /w/internal/check
for v in Kept refactor.Kept mutation.Kept result.Kept; do
  rf "inject $v Check CheckTreeOf CheckTree" > /w/.poc/118.out 2>&1; echo "$v rf rc=$? files=$(grep -c '^+++' /w/.poc/118.out)"; grep -v '^[-+ @]\|^diff' /w/.poc/118.out | head -4
done
cd /w; chown -R 1000:1000 internal cmd
gofmt -l internal cmd | head -5
go build ./... 2>&1 | head -20; echo BUILD-DONE
echo "vet lines: $(go vet ./... 2>&1 | grep -vc '^#')"; go vet ./... 2>&1 | grep -v "^#" | head -12
echo "functions still reading a Kept variable (production):"; grep -rnE --include=*.go --exclude=*_test.go "[^.a-zA-Z]Kept\b|[a-z]+\.Kept\b" internal cmd | grep -v "/kept.go:\|internal/lang/\|internal/covermap/\|internal/cycle/\|internal/runner/\|internal/runport/" | cut -c1-150
echo "signatures with the port: $(grep -rhE --include=*.go --exclude=*_test.go '^func .*\(kept runport\.KeptMaps' internal | wc -l)"; grep -rhE --include=*.go --exclude=*_test.go '^func .*kept runport\.KeptMaps.*kept[0-9A-Za-z]* runport\.KeptMaps' internal | cut -c1-140 | head -5
