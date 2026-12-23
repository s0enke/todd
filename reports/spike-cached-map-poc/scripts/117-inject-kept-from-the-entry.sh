export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf inject, run in check: base's port variable is handed down from check's three entry functions
cd /w/internal/check
rf 'inject base.Kept Check CheckTreeOf CheckTree' > /w/.poc/117.out 2>&1; echo "rf rc=$?"; grep -v '^[-+ @]\|^diff' /w/.poc/117.out | head -8
cd /w; chown -R 1000:1000 internal cmd
gofmt -l internal cmd | head -5
go build ./... 2>&1 | head -20 && echo BUILD-DONE
go vet ./... 2>&1 | grep -v "^#" | head -30; echo "vet lines: $(go vet ./... 2>&1 | grep -vc '^#')"
echo "base functions still reading the variable:"; grep -n "\bKept\b" internal/base/*.go | grep -v _test | cut -c1-140
echo "signatures with the port: $(grep -rhE --include=*.go --exclude=*_test.go '^func .*\(kept runport\.KeptMaps' internal | wc -l)"
