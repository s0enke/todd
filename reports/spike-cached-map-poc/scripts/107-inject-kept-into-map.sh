export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf inject: base.Map takes the port as a parameter; its 26 callers in five packages hand theirs in
cd /w/internal/base
rf 'inject Kept RemovalEndedRun' 2>&1 | head -20
cd /w; chown -R 1000:1000 internal
gofmt -l internal | head; go build ./... && echo BUILD-OK; go vet ./internal/... && echo VET-OK
grep -n "^func Map" internal/base/mapfile.go; echo "callers: $(grep -rn "Map(Kept, " internal --include=*.go | wc -l)"
