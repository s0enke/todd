export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
# gopls extracts each map save in check.go (bottom-up, so the lines above stay), one function per site.
f=internal/check/check.go
for L in 206 127 99 95; do
  gopls codeaction -kind=refactor.extract.function -exec -w "$f:$L:2-$((L+2)):3" || exit 1
done
grep -n "newFunction" $f
go build ./... && echo OK
