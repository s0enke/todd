export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
go version && gopls version | head -2 && go env GOFLAGS && go build ./... && echo BUILD-OK
