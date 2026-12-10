package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
)

// oneBuildVetted is oneBuildOut with a failed one build's vet findings
// (#1272): vet gives the lines of each switched file it rejects, and a
// mutant whose arm holds one falls back to its own build, as "vet finding";
// the one build runs again without it.
func oneBuildVetted(root, pkg string, plan []mutant, build func(overlay, out string) string, vet func(overlay string) map[string][]int) (map[int]fallbackKind, string) {
	_, _ = oneBuildOut(root, pkg, plan, build)
	vetted := map[int]bool{}
	for file, lines := range vet(filepath.Join(".todd-passone", "sw_overlay.json")) {
		src, _ := os.ReadFile(file)
		for _, line := range lines {
			n, _ := armAt(src, line)
			vetted[n] = true
		}
	}
	var rest []mutant
	for _, m := range plan {
		if !vetted[m.N] {
			rest = append(rest, m)
		}
	}
	fell, out := oneBuildOut(root, pkg, rest, build)
	for n := range vetted {
		fell[n] = "vet finding"
	}
	return fell, out
}

// armAt is the mutant whose arm of the switched file src holds line
// (#1272), and false when no arm does: mutantAt's, for the line's start, as
// render sets each arm on lines of its own.
func armAt(src []byte, line int) (int, bool) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, 0) // render's output
	return mutantAt(file, &ast.Ident{NamePos: fset.File(file.Pos()).LineStart(line)})
}
