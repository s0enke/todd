export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf inject, run in cmd/todd: the one port variable is read in cmd/todd's functions only and handed down from there
cd /w/cmd/todd
fns=$(awk '/^func /{fn=$2; sub(/\(.*/,"",fn)} /check\.[A-Z][A-Za-z]+\(/{print fn}' *.go | sort -u | grep -v _test | tr '\n' ' '); echo "boundaries: $fns"
rf "inject base.Kept $fns" > /w/.poc/121.out 2>&1; echo "rf rc=$? files=$(grep -c '^+++' /w/.poc/121.out)"; grep -v '^[-+ @]\|^diff' /w/.poc/121.out | sort | uniq -c | sort -rn | cut -c1-200 | head -12
cd /w; chown -R 1000:1000 internal cmd *.go 2>/dev/null
gofmt -l . 2>/dev/null | head -5; go build ./... 2>&1 | head -10; echo BUILD-DONE
go vet ./... 2>&1 | grep -v "^#" | sed 's/:[0-9]*:[0-9]*:/:/' | sort | uniq -c | sort -rn | cut -c1-170 | head -15
