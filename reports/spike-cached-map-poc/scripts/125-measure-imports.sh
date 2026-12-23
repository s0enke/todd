export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd /w
for p in added check mutation refactor testedit weakened result; do
  echo "$p imports base: $(go list -deps ./internal/$p | grep -c 'todd/internal/base$')  direct: $(go list -f '{{join .Imports "\n"}}' ./internal/$p | grep -c 'todd/internal/base$')"
done
echo "base deps among core: $(go list -deps ./internal/base | grep 'todd/internal/' | sed 's|.*internal/||' | tr '\n' ' ')"
echo "runner deps: $(go list -deps ./internal/runner | grep 'todd/internal/' | sed 's|.*internal/||' | tr '\n' ' ')"
echo "who imports runner (prod): $(go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./... | grep 'todd/internal/runner\b' | cut -d: -f1 | sed 's|.*todd/||' | tr '\n' ' ')"
