export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
n=$(grep -n "^type MapsBuilder" internal/base/kept.go | cut -d: -f1)
gopls rename -w internal/base/kept.go:$n:6 MapsBroker 2>&1 | tail -3; echo "rename type rc=$?"
n=$(grep -n "^var MapsFor " internal/base/kept.go | cut -d: -f1)
gopls rename -w internal/base/kept.go:$n:5 Broker 2>&1 | tail -3; echo "rename var rc=$?"
chown -R 1000:1000 internal cmd
gofmt -l internal cmd | head; go build ./... 2>&1 | head; echo BUILD-DONE; go vet ./... 2>&1 | head -20; echo VET-DONE
echo "MapsBuilder left: $(grep -rnw MapsBuilder --include=*.go . | wc -l); base.MapsFor left: $(grep -rn 'base\.MapsFor' --include=*.go . | wc -l); base.Broker: $(grep -rn 'base\.Broker' --include=*.go . | wc -l); MapsBroker: $(grep -rnw MapsBroker --include=*.go . | wc -l)"
git -c safe.directory=/w diff --stat HEAD | tail -1
cat internal/base/kept.go
