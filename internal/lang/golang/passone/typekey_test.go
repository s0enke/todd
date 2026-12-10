package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A constant key of a composite literal must stay constant (#1105, roborev
// 584): an array or slice index key is a constant position, and a duplicate
// constant map key is a compile error a closure would hide. Such a site falls
// back as a constant context; a non-constant map key still switches.
func TestTypeAtCompositeKey(t *testing.T) {
	src := `package calc

const n = 2

func f(x int) ([]int, map[int]int) {
	return []int{n + 1: 5}, map[int]int{x + 1: 5}
}
`
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/e\n\ngo 1.25\n",
		"calc/calc.go": src,
	})
	ti, err := typeInfo(root, "calc")
	if err != nil {
		t.Fatal(err)
	}
	at := func(s string) (int, int) { i := strings.Index(src, s); return i, i + len(s) }

	for _, r := range []struct {
		site, wantType, wantReason string
	}{
		{"n + 1", "", "constant context"},
		{"x + 1", "int", ""},
	} {
		start, end := at(r.site)
		gotType, gotReason := ti.typeAt("calc.go", start, end)
		if gotType != r.wantType || gotReason != r.wantReason {
			t.Errorf("%s: typeAt = (%q, %q); want (%q, %q)", r.site, gotType, gotReason, r.wantType, r.wantReason)
		}
	}
}
