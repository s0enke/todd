package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeAt finds a mutation site in the type-checked package by its file's base
// name and its byte range, as the planner's own parse of the same bytes gives
// it, and returns exprType's verdict there (#1105): the deepest expression that
// spans exactly the range, with its parent for the constant check.
func TestTypeAt(t *testing.T) {
	src := `package calc

import "time"

func add(a, b int) int { return a + b }

const kDur = time.Second * 2
`
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/e\n\ngo 1.25\n",
		"calc/calc.go": src,
		"calc/aaa.go":  "package calc\n\nvar first = 1\n",
	})
	ti, err := typeInfo(root, "calc")
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) (int, int) { i := strings.Index(src, s); return i, i + len(s) }

	rows := []struct {
		name, base, site     string
		wantType, wantReason string
	}{
		{"a typed operand switches", "calc.go", "a + b", "int", ""},
		{"a constant operand reads its parent", "calc.go", "time.Second", "", "constant operand of a constant expression"},
		{"the parent is the enclosing node, not the last one visited", "calc.go", "2", "", "constant operand of a constant expression"},
		{"another file has no site", "zzz.go", "a + b", "", "no type info for the file"},
		{"a range no expression spans", "calc.go", "return a", "", "no expression at the site"},
	}
	for _, r := range rows {
		start, end := at(r.site)
		gotType, gotReason := ti.typeAt(r.base, start, end)
		if gotType != r.wantType || gotReason != r.wantReason {
			t.Errorf("%s: typeAt = (%q, %q); want (%q, %q)", r.name, gotType, gotReason, r.wantType, r.wantReason)
		}
	}
}
