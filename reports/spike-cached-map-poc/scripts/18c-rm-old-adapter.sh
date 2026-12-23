export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf rm of a type leaves its methods: name each method too.
(cd internal/runner && rf 'rm realMaps.Shadow realMaps.Standing realMaps.Conversions realMaps.Units realMaps.Passed realMaps.LogLine realMaps') || exit 1
chown -R 1000:1000 internal/runport internal/runner
for f in internal/runport/cached/maprules.go internal/runner/mapreal.go; do echo "== $f"; cat $f; done
go build ./... 2>&1 | head; go vet ./internal/runner ./internal/runport/... 2>&1 | head -5; echo "importers of cached:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "runport/cached" | cut -d: -f1
