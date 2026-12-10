package main

import (
	"go/ast"
	"go/types"
	"testing"
)

// An index whose operand go/types recorded no type for (#1105, roborev 592),
// such as a variable a cgo file declares, which go/types does not read: whether
// it is a map is unknown, so the constant index counts as checked, and the
// helper does not panic on the missing type.
func TestCheckedOperandUntypedIndexed(t *testing.T) {
	ti := &typed{info: &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}}
	idx := ast.NewIdent("k")
	parent := &ast.IndexExpr{X: ast.NewIdent("tbl"), Index: idx}
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("checkedOperand panicked: %v", r)
		}
	}()

	if !ti.checkedOperand(parent, idx) {
		t.Error("checkedOperand = false; want true for an index into an operand with no recorded type")
	}
}
