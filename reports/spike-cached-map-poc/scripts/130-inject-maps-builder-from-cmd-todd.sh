export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf inject, run in cmd/todd: the builder of the maps port is read in cmd/todd only and handed down
cd /w; gofmt -w internal/base/kept.go; go build ./internal/base || exit 1
cd /w/cmd/todd
fns=$(awk '/^func /{fn=$2; sub(/\(.*/,"",fn)} /check\.[A-Z][A-Za-z]+\(/{print fn}' *.go | sort -u | grep -v _test | tr '\n' ' '); echo "boundaries: $fns"
rf "inject base.MapsFor $fns" > /w/.poc/130.out 2>&1; echo "rf rc=$?"; grep -v '^[-+ @]\|^diff' /w/.poc/130.out | sort | uniq -c | sort -rn | cut -c1-200 | head -12
cd /w; chown -R 1000:1000 internal cmd *.go 2>/dev/null
gofmt -l . 2>/dev/null | grep -v "^poc/\|^research/" | head -5; go build ./... 2>&1 | head -10; echo BUILD-DONE
go vet ./... 2>&1 | grep -v "^#" | sed 's/:[0-9]*:[0-9]*:/:/' | sort | uniq -c | sort -rn | cut -c1-170 | head -15; echo VET-DONE
echo "base.MapsFor reads: cmd/todd $(grep -n 'base\.MapsFor' cmd/todd/*.go | grep -vc _test), other prod: "; grep -rn --include=*.go --exclude=*_test.go 'base\.MapsFor' internal | cut -c1-120
echo "tests passing base.MapsFor: $(grep -rn --include=*_test.go 'base\.MapsFor' . | wc -l) places in $(grep -rl --include=*_test.go 'base\.MapsFor' . | wc -l) files"
echo "param names:"; grep -rhoE --include=*.go --exclude=*_test.go "\b[a-zA-Z_]+ base\.MapsBuilder|\b[a-zA-Z_]+ MapsBuilder" internal cmd | awk '{print $1}' | sort | uniq -c
grep -n "^func Check(" internal/check/check.go | cut -c1-260
