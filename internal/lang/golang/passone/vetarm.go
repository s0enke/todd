package main

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// armAt is the mutant whose arm of the switched file src holds line
// (#1272), and false when no arm does: mutantAt's, for the line's start, as
// render sets each arm on lines of its own.
func armAt(src []byte, line int) (int, bool) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, 0) // render's output
	return mutantAt(file, &ast.Ident{NamePos: fset.File(file.Pos()).LineStart(line)})
}
