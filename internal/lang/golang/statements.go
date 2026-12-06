package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// StatementLines maps each line of a statement in a function body to the
// line the statement starts on (#260): coverage counts a statement where it
// starts. A simple statement owns all its lines, an if, for, range, switch
// or select only its header up to `{`; a statement inside owns its own
// lines. A switch owns its case lines too: it evaluates them, though Go's
// coverage counts a case only from its body on (#331). A select owns its
// comm-clause lines likewise: it evaluates every channel operand and send
// value on entry (#1088). Other lines outside any statement (signatures,
// braces, the case lines of type switches, comments and blank lines between
// statements, package-level declarations) are absent: Go's coverage puts no
// counter there.
func (Go) StatementLines(src []byte) (map[int]int, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	lines := map[int]int{}
	var stmt func(ast.Stmt)
	list := func(l []ast.Stmt) {
		for _, s := range l {
			stmt(s)
		}
	}
	stmt = func(s ast.Stmt) {
		start := fset.Position(s.Pos()).Line
		own := func(end token.Pos) {
			for l := start; l <= fset.Position(end).Line; l++ {
				lines[l] = start
			}
		}
		switch s := s.(type) {
		case *ast.BlockStmt:
			list(s.List)
		case *ast.CaseClause:
			list(s.Body)
		case *ast.CommClause:
			list(s.Body)
		case *ast.LabeledStmt:
			stmt(s.Stmt)
		case *ast.IfStmt:
			own(s.Body.Lbrace)
			stmt(s.Body)
			if s.Else != nil {
				stmt(s.Else)
			}
		case *ast.ForStmt:
			own(s.Body.Lbrace)
			stmt(s.Body)
		case *ast.RangeStmt:
			own(s.Body.Lbrace)
			stmt(s.Body)
		case *ast.SwitchStmt:
			own(s.Body.Lbrace)
			for _, c := range s.Body.List { // the switch evaluates its case lines (#331)
				cc := c.(*ast.CaseClause)
				for l := fset.Position(cc.Case).Line; l <= fset.Position(cc.Colon).Line; l++ {
					lines[l] = start
				}
			}
			stmt(s.Body)
		case *ast.TypeSwitchStmt:
			own(s.Body.Lbrace)
			stmt(s.Body)
		case *ast.SelectStmt:
			own(s.Body.Lbrace)
			for _, c := range s.Body.List { // the select evaluates its comm-clause lines (#1088)
				cc := c.(*ast.CommClause)
				for l := fset.Position(cc.Case).Line; l <= fset.Position(cc.Colon).Line; l++ {
					lines[l] = start
				}
			}
			stmt(s.Body)
		default:
			own(s.End())
			ast.Inspect(s, func(n ast.Node) bool {
				if fl, ok := n.(*ast.FuncLit); ok {
					stmt(fl.Body)
					return false
				}
				return true
			})
		}
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			stmt(fn.Body)
		}
	}
	return lines, nil
}
