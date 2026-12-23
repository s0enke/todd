export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gofmt sorts the import blocks the package move left unsorted.
n=$(gofmt -l internal cmd | wc -l); gofmt -w $(gofmt -l internal cmd); chown -R 1000:1000 internal cmd
echo "formatted $n files; left: $(gofmt -l internal cmd | wc -l)"
go build ./... && go vet ./... && echo BUILD-VET-OK
