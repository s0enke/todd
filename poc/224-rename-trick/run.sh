#!/bin/bash
# PoC for #224: coverage of test helpers through the rename trick
# (research/coverage-of-test-files.md §3). In a copy of todd's root
# package every test file becomes a non-test file (lines kept, Test*
# renamed to covTest*), a generated zz_cov_test.go wraps them, and
# package todd_test becomes package todd. Then one test runs with
# coverage and the helper functions it ran are listed.
#
# Usage: TODD_EXEC='docker compose run --rm -T go' ./run.sh <empty work dir> [test]
# The repo is never changed; the copy is todd at $rev.
set -eu
work=$(mkdir -p "$1" && cd "$1" && pwd)
test=${2:-TestCorpusIntegrity}
repo=$(cd "$(dirname "$0")/../.." && pwd)
rev=${REV:-HEAD}
rm -rf "$work/tree" && mkdir "$work/tree"
git -C "$repo" archive "$rev" | tar -x -C "$work/tree"
cd "$work/tree"
mkdir .rw
cat > .rw/main.go <<'EOF'
// The rename, by go/parser: only real declarations, never code in strings.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	var wrappers []string
	files, _ := filepath.Glob("*_test.go")
	sort.Strings(files)
	for _, f := range files {
		src, _ := os.ReadFile(f)
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, f, src, parser.ParseComments)
		if err != nil {
			panic(err)
		}
		type edit struct {
			off      int
			old, new string
		}
		// package todd_test -> todd: one package, so helpers may live in non-test files
		edits := []edit{{fs.Position(file.Name.Pos()).Offset, file.Name.Name, strings.TrimSuffix(file.Name.Name, "_test")}}
		tagged := false // a //go:build file stays a test file (here: corpus_php_test.go)
		for _, cg := range file.Comments {
			for _, c := range cg.List {
				tagged = tagged || strings.HasPrefix(c.Text, "//go:build") && c.Pos() < file.Package
			}
		}
		if !tagged {
			for _, d := range file.Decls {
				fd, ok := d.(*ast.FuncDecl)
				n := ""
				if ok && fd.Recv == nil {
					n = fd.Name.Name
				}
				if !strings.HasPrefix(n, "Test") && !strings.HasPrefix(n, "Benchmark") && !strings.HasPrefix(n, "Fuzz") {
					continue
				}
				p := fd.Type.Params.List[0]
				typ := string(src[fs.Position(p.Type.Pos()).Offset:fs.Position(p.Type.End()).Offset])
				v := p.Names[0].Name
				edits = append(edits, edit{fs.Position(fd.Name.Pos()).Offset, n, "cov" + n})
				wrappers = append(wrappers, fmt.Sprintf("func %s(%s %s) { cov%s(%s) }", n, v, typ, n, v))
			}
		}
		sort.Slice(edits, func(i, j int) bool { return edits[i].off > edits[j].off })
		out := src
		for _, e := range edits {
			out = append(append(append([]byte{}, out[:e.off]...), e.new...), out[e.off+len(e.old):]...)
		}
		if tagged {
			os.WriteFile(f, out, 0o644)
			continue
		}
		os.Remove(f)
		os.WriteFile(strings.TrimSuffix(f, "_test.go")+"_cov.go", out, 0o644)
	}
	os.WriteFile("zz_cov_test.go", []byte("package todd\n\nimport \"testing\"\n\n"+strings.Join(wrappers, "\n")+"\n"), 0o644)
	fmt.Println(len(wrappers), "wrappers")
}
EOF
cp "$repo/compose.yaml" .
$TODD_EXEC sh -c "go run ./.rw && rm -rf .rw && go vet . && mkdir -p cov && go test -count=1 -cover -coverpkg=./... -run '^$test\$' . -args -test.gocoverdir=\$PWD/cov && go tool covdata textfmt -i=cov -o prof.txt"
# The helper functions whose blocks ran, by file (lines map 1:1 to the test files).
for f in *_cov.go; do
	grep "^github.com/s0enke/todd/$f:" prof.txt | awk '$NF>0' | sed 's/.*://; s/\..*//' | sort -un |
		while read -r l; do awk -v l="$l" 'NR<=l && /^func /{n=$0} NR==l{sub(/[({].*/, "", n); print FILENAME": "n; exit}' "$f"; done
done | sort -u
