export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
go build ./... && echo BUILD-OK; go vet ./... && echo VET-OK
gofmt -l internal cmd | head
echo "who imports the adapter:"; go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep "runport/cached" | cut -d: -f1 | grep -v "runport/cached$"
echo "who imports it in tests only:"; go list -f '{{.ImportPath}}: {{join .TestImports " "}} {{join .XTestImports " "}}' ./... | grep "runport/cached" | cut -d: -f1
