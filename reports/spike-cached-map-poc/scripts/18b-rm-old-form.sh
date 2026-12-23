export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# rf deletes the old form: the rules function and its seven-ask port in cached, and the adapter of it in runner.
(cd internal/runport/cached && rf 'rm Map Real') || exit 1
(cd internal/runner && rf 'rm realMaps') || exit 1
chown -R 1000:1000 internal/runport internal/runner
ls internal/runport/cached internal/runner/mapreal.go; cat internal/runport/cached/maprules.go internal/runner/mapreal.go 2>/dev/null | head -20
go build ./... 2>&1 | head; go vet ./internal/runner ./internal/runport/... 2>&1 | head -5; echo "importers of cached:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "runport/cached" | cut -d: -f1
