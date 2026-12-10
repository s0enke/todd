package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A constant case value of an expression switch must stay constant (#1105): a
// duplicate constant case is a compile error, and a closure would hide it, so
// a mutant whose own build does not compile would run. Such a site falls back
// as a constant context; a non-constant case value still switches.
func TestTypeAtCaseValue(t *testing.T) {
	src := `package calc

const n = 2

func f(x, y int) int {
	switch x {
	case n + 1:
		return 1
	case y + 1:
		return 2
	}
	return 0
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
		{"y + 1", "int", ""},
	} {
		start, end := at(r.site)
		gotType, gotReason := ti.typeAt("calc.go", start, end)
		if gotType != r.wantType || gotReason != r.wantReason {
			t.Errorf("%s: typeAt = (%q, %q); want (%q, %q)", r.site, gotType, gotReason, r.wantType, r.wantReason)
		}
	}
}
