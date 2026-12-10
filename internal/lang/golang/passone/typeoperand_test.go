package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A constant index, divisor or shift count must stay constant (#1105): Go
// checks it at compile time (an index out of range or negative, a division by
// zero, a negative shift), and a closure would turn that compile error into a
// runtime panic, so a mutant whose own build does not compile would run. Such
// a site falls back as a constant context; a non-constant one still switches.
func TestTypeAtCheckedOperand(t *testing.T) {
	src := `package calc

func f(a [3]int, s []int, m map[int]int, x, y int) int {
	x /= 3
	return a[1] + s[:2][0] + x%4 + x<<uint(5) + x/6 + s[y+1] + x/(y+2) + 7/x + m[8] + int(string("abc")[x])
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
	// at is the range of the last len(site) bytes of the first occurrence of
	// in, so a one-digit site is found by its surroundings.
	at := func(in, site string) (int, int) {
		i := strings.Index(src, in) + len(in) - len(site)
		return i, i + len(site)
	}

	for _, r := range []struct {
		in, site, wantType, wantReason string
	}{
		{"x /= 3", "3", "", "constant context"},
		{"a[1", "1", "", "constant context"},
		{"s[:2", "2", "", "constant context"},
		{"x%4", "4", "", "constant context"},
		{"x<<uint(5)", "uint(5)", "", "constant context"},
		{"x/6", "6", "", "constant context"},
		{"s[y+1", "y+1", "int", ""},
		{"x/(y+2", "y+2", "int", ""},
		{"+ 7", "7", "int", ""},
		{"m[8", "8", "int", ""},
		{`string("abc")`, `string("abc")`, "string", ""},
	} {
		start, end := at(r.in, r.site)
		gotType, gotReason := ti.typeAt("calc.go", start, end)
		if gotType != r.wantType || gotReason != r.wantReason {
			t.Errorf("%s: typeAt = (%q, %q); want (%q, %q)", r.in, gotType, gotReason, r.wantType, r.wantReason)
		}
	}
}
