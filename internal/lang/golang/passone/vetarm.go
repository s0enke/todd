package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
)

// armAt is the mutant whose arm of the switched file src holds line
// (#1272), and false when no arm does: an expression site's case of its
// switch on toddMutant. render sets each arm on lines of its own.
func armAt(src []byte, line int) (int, bool) {
	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "x.go", src, 0) // render's output
	n, found := 0, false
	ast.Inspect(file, func(node ast.Node) bool {
		sw, ok := node.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		if tag, isIdent := sw.Tag.(*ast.Ident); !isIdent || tag.Name != "toddMutant" {
			return true
		}
		for _, s := range sw.Body.List {
			c := s.(*ast.CaseClause)
			if fset.Position(c.Pos()).Line <= line && line <= fset.Position(c.End()).Line {
				n, _ = strconv.Atoi(c.List[0].(*ast.BasicLit).Value)
				found = true
			}
		}
		return true
	})
	return n, found
}
