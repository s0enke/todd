package main

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// emptyIfCondition says whether the mutant mut of the file orig only changes
// the comparison of an if with an empty body and no else (#1294): its
// operands run as before and either branch does nothing, so no test can
// detect it.
func emptyIfCondition(orig, mut []byte) bool {
	a, _ := parser.ParseFile(token.NewFileSet(), "", orig, 0)
	b, _ := parser.ParseFile(token.NewFileSet(), "", mut, 0)
	var parent, site ast.Node // the deepest differing node and the one above it
	for _, p := range sitePath(a, b) {
		parent, site = site, p.a
	}
	cond, _ := site.(*ast.BinaryExpr)
	stmt, ok := parent.(*ast.IfStmt)
	return ok && stmt.Cond == cond && comparison(cond.Op) && len(stmt.Body.List) == 0 && stmt.Else == nil
}

// comparison says whether op is a comparison operator.
func comparison(op token.Token) bool {
	switch op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	}
	return false
}
