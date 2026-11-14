package added

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var a, b, c = lang.Mutant{File: "calc.go", Line: 4}, lang.Mutant{File: "calc.go", Line: 5}, lang.Mutant{File: "calc.go", Line: 6}

// one is a unit of the added test TestNew.
var one = []lang.Unit{{Package: "example.com/calc", Test: "TestNew"}}

// The kills are what the added tests detect, of the mutants no test of
// their own package detected (pass 1, #623): b, which they miss, and c,
// which none of them ran, are none. No run of the project's tests (pass 2)
// follows.
func TestKillsAreWhatAddedTestsDetect(t *testing.T) {
	var ranAdded []lang.Mutant
	units := func(m lang.Mutant) []lang.Unit {
		if m == c {
			return nil
		}
		return one
	}

	kills, problem := Kills([]lang.Mutant{a, b, c}, units, func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		ranAdded = ms
		return []bool{true, false}, ""
	})

	if problem != "" || !slices.Equal(ranAdded, []lang.Mutant{a, b}) || !slices.Equal(kills, []lang.Mutant{a}) {
		t.Errorf("added tests ran %v, kills %v, problem %q; want a and b, a", ranAdded, kills, problem)
	}
}

// A problem in the added tests' run is the result's problem.
func TestKillsProblem(t *testing.T) {
	_, problem := Kills([]lang.Mutant{a}, func(lang.Mutant) []lang.Unit { return one }, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return nil, "added failed"
	})

	if problem != "added failed" {
		t.Errorf("problem %q, want %q", problem, "added failed")
	}
}

// Units keeps the units of the named tests in the package, data sets
// (subtests, Q62) included.
func TestUnits(t *testing.T) {
	covering := []lang.Unit{
		{Package: "example.com/calc", Test: "TestNew"},
		{Package: "example.com/calc", Test: "TestNew/zero"},
		{Package: "example.com/calc", Test: "TestOld"},
		{Package: "example.com/calc/e2e", Test: "TestNew"},
	}

	var got []string
	for _, u := range Units(covering, "example.com/calc", []string{"TestNew"}) {
		got = append(got, u.Package+" "+u.Test)
	}

	if want := []string{"example.com/calc TestNew", "example.com/calc TestNew/zero"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
