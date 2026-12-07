package lost

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Gone are the lost mutants of a test edit: missed after it and detected
// before it (was), with the units of the edited package from the coverage
// map, as the mutation tool ran them. Here a and b were both; d was missed
// but never detected, and TestO is another package's.
func TestGone(t *testing.T) {
	a := lang.Mutant{File: "calc/calc.go", Line: 4, Mutator: "statement/remove"}
	b := lang.Mutant{File: "calc/calc.go", Line: 8, Mutator: "statement/remove"}
	d := lang.Mutant{File: "calc/calc.go", Line: 16, Mutator: "statement/remove"}
	cov := lang.CoverageMap{
		Units:    []lang.Unit{{Package: "example.com/calc", Test: "TestA"}, {Package: "example.com/other", Test: "TestO"}},
		Packages: map[string]string{"example.com/calc": "calc", "example.com/other": "other"},
	}

	gone, units := Gone(map[lang.Mutant]bool{a: true, b: true, d: true}, map[lang.Mutant]bool{a: true, b: true, d: false}, cov, "calc")

	slices.SortFunc(gone, func(x, y lang.Mutant) int { return x.Line - y.Line })
	if !slices.Equal(gone, []lang.Mutant{a, b}) {
		t.Errorf("gone %v, want %v and %v: d was missed but never detected", gone, a, b)
	}
	if len(units) != 1 || units[0].Package != "example.com/calc" || units[0].Test != "TestA" {
		t.Errorf("units %v, want only the calc package's TestA", units)
	}
}
