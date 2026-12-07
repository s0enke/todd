package main

import (
	"go/ast"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// exprType classifies a mutation site into the type a typed closure must return,
// or a reason the planner cannot switch it (#1105). The reasons are read from
// go/types: a package qualifier is not recorded at all, a type expression and a
// multi-value or untyped expression have no single value type, an addressable
// expression's address would not survive the closure, a constant operand would
// stop folding, and a type with no name in scope cannot be written.
func TestExprType(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod": "module example.com/e\n\ngo 1.25\n",
		"calc/calc.go": `package calc

import "time"

func foo() int          { return 0 }
func two() (int, error) { return 0, nil }

const kDur = time.Second * 2

const kLit = 5

var arr [3]int

var (
	vConv  = int(0)
	vIndex = arr[1]
	vSlice = []int{}
	vSum   = foo() + 1
	vSel   = time.Second
)

func pair() {
	_, _ = two()
}
`,
	})

	ti, err := typeInfo(root, "calc")
	if err != nil {
		t.Fatal(err)
	}

	parents := parentMap(ti)
	file := ti.files[0]

	varExpr := func(name string) ast.Expr {
		e, _ := findVar(ti, name)
		if e == nil {
			t.Fatalf("var %s not found in fixture", name)
		}
		return e
	}
	call := func(name string) *ast.CallExpr { return varExpr(name).(*ast.CallExpr) }
	binary := func(name string) *ast.BinaryExpr { return varExpr(name).(*ast.BinaryExpr) }
	selector := func(name string) *ast.SelectorExpr { return varExpr(name).(*ast.SelectorExpr) }

	twoCall, _ := findInFunc(ti, "pair", func(e ast.Expr) bool { _, ok := e.(*ast.CallExpr); return ok })

	rows := []struct {
		name       string
		node       ast.Expr
		wantType   string
		wantReason string
	}{
		{"package qualifier is not recorded", selector("vSel").X, "", "untyped expression"},
		{"type expression", call("vConv").Fun, "", "type expression"},
		{"untyped constant", varExpr("kLit"), "", "untyped expression"},
		{"multi-value call", twoCall, "", "multi-value expression"},
		{"addressable index", varExpr("vIndex"), "", "addressable expression"},
		{"constant operand of a constant expression", binary("kDur").X, "", "constant operand of a constant expression"},
		{"unnameable composite", varExpr("vSlice"), "", "unnameable type"},
		{"nameable with a non-constant parent", binary("vSum").X, "int", ""},
	}

	for _, r := range rows {
		gotType, gotReason := ti.exprType(file, r.node, parents[r.node])
		if gotType != r.wantType || gotReason != r.wantReason {
			t.Errorf("%s: exprType = (%q, %q); want (%q, %q)", r.name, gotType, gotReason, r.wantType, r.wantReason)
		}
	}
}

func parentMap(ti *typed) map[ast.Node]ast.Node {
	parents := map[ast.Node]ast.Node{}
	for _, f := range ti.files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if len(stack) > 0 {
				parents[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
			return true
		})
	}
	return parents
}
