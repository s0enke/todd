package main

import (
	"go/ast"
	"strconv"
)

// mutantAt is the mutant number of the switch branch that holds node, and
// whether one does (#1119). The planner renders each mutant as
// `if toddMutant == N { … }` or a `case N:` of a `switch toddMutant`, so a type
// error inside a branch maps to that mutant by its node; a node in no branch
// (the original) belongs to the whole-package fallback. The innermost holder
// wins, since a switch can nest in another's original branch.
func mutantAt(file *ast.File, node ast.Node) (int, bool) {
	var n int
	found := false
	ast.Inspect(file, func(outer ast.Node) bool {
		switch outer := outer.(type) {
		case *ast.IfStmt:
			if lit := toddMutantLit(outer.Cond); lit != nil && contains(outer.Body, node) {
				n, found = num(lit), true
			}
		case *ast.SwitchStmt:
			if isToddMutant(outer.Tag) {
				for _, c := range outer.Body.List {
					cc := c.(*ast.CaseClause)
					if contains(cc, node) {
						n, found = num(cc.List[0].(*ast.BasicLit)), true
					}
				}
			}
		}
		return true
	})
	return n, found
}

// isToddMutant is true when e is the toddMutant variable the planner switches on.
func isToddMutant(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == "toddMutant"
}

// toddMutantLit is the integer literal N of a `toddMutant == N` condition, or
// nil when e is an original condition in the switched source.
func toddMutantLit(e ast.Expr) *ast.BasicLit {
	be, ok := e.(*ast.BinaryExpr)
	if !ok || !isToddMutant(be.X) {
		return nil
	}
	return be.Y.(*ast.BasicLit)
}

// num is the value of an integer literal the planner wrote into a switch.
func num(lit *ast.BasicLit) int {
	n, _ := strconv.Atoi(lit.Value)
	return n
}
