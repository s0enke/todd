// Throwaway PoC: translate a tiny pure Go function (int params, if/return,
// + - * comparisons && || !) to SMT-LIB over 64-bit bitvectors, one file per
// single-operator mutant: assert original != mutant. unsat = proven
// equivalent, sat = z3 model is an input that tells them apart.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

var swaps = map[token.Token][]token.Token{
	token.GEQ: {token.GTR, token.LSS}, token.GTR: {token.GEQ, token.LEQ},
	token.LEQ: {token.LSS, token.GTR}, token.LSS: {token.LEQ, token.GEQ},
	token.EQL: {token.NEQ}, token.NEQ: {token.EQL},
	token.ADD: {token.SUB}, token.SUB: {token.ADD}, token.MUL: {token.ADD},
	token.LAND: {token.LOR}, token.LOR: {token.LAND},
}

var smtOp = map[token.Token]string{
	token.ADD: "bvadd", token.SUB: "bvsub", token.MUL: "bvmul",
	token.GEQ: "bvsge", token.GTR: "bvsgt", token.LEQ: "bvsle", token.LSS: "bvslt",
	token.EQL: "=", token.NEQ: "distinct", token.LAND: "and", token.LOR: "or",
}

func expr(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.BasicLit:
		return fmt.Sprintf("(_ bv%s 64)", e.Value)
	case *ast.ParenExpr:
		return expr(e.X)
	case *ast.UnaryExpr:
		if e.Op == token.NOT {
			return "(not " + expr(e.X) + ")"
		}
		if e.Op == token.SUB {
			return "(bvneg " + expr(e.X) + ")"
		}
	case *ast.BinaryExpr:
		return "(" + smtOp[e.Op] + " " + expr(e.X) + " " + expr(e.Y) + ")"
	}
	panic(fmt.Sprintf("unsupported expr %T", e))
}

func stmts(list []ast.Stmt) string {
	switch s := list[0].(type) {
	case *ast.ReturnStmt:
		return expr(s.Results[0])
	case *ast.IfStmt:
		return "(ite " + expr(s.Cond) + " " + stmts(s.Body.List) + " " + stmts(list[1:]) + ")"
	}
	panic(fmt.Sprintf("unsupported stmt %T", list[0]))
}

func binaries(fn *ast.FuncDecl) (out []*ast.BinaryExpr) {
	ast.Inspect(fn, func(n ast.Node) bool {
		if b, ok := n.(*ast.BinaryExpr); ok && swaps[b.Op] != nil {
			out = append(out, b)
		}
		return true
	})
	return
}

func main() {
	os.MkdirAll("out", 0o755)
	files, _ := filepath.Glob("cases/*.go")
	for _, f := range files {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			panic(err)
		}
		fn := file.Decls[0].(*ast.FuncDecl)
		var decl strings.Builder
		for _, p := range fn.Type.Params.List {
			for _, n := range p.Names {
				fmt.Fprintf(&decl, "(declare-const %s (_ BitVec 64))\n", n.Name)
			}
		}
		orig := stmts(fn.Body.List)
		name := strings.TrimSuffix(filepath.Base(f), ".go")
		for i, b := range binaries(fn) {
			old := b.Op
			for _, op := range swaps[old] {
				b.Op = op
				mut := stmts(fn.Body.List)
				b.Op = old
				line := fset.Position(b.Pos()).Line
				out := fmt.Sprintf("out/%s_%d_%s.smt2", name, i, strings.NewReplacer(">", "gt", "<", "lt", "=", "eq", "!", "not", "&", "and", "|", "or", "+", "add", "-", "sub", "*", "mul").Replace(op.String()))
				body := fmt.Sprintf("; %s line %d: %s -> %s\n%s(assert (distinct %s %s))\n(check-sat)\n(get-model)\n", name, line, old, op, decl.String(), orig, mut)
				os.WriteFile(out, []byte(body), 0o644)
			}
		}
	}
}
