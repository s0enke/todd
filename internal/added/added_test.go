package added

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

var a, b, c = lang.Mutant{File: "calc.go", Line: 4}, lang.Mutant{File: "calc.go", Line: 5}, lang.Mutant{File: "calc.go", Line: 6}

// one is a unit of the added test TestNew.
var one = []lang.Unit{{Package: "example.com/calc", Test: "TestNew"}}

// The added tests run first, the old tests only on what they detect
// (#445): b, which the added tests miss, and c, which none of them ran,
// never meet the old tests. The kills are what the old tests did not
// detect before.
func TestKillsRunsOldTestsOnlyOnWhatAddedTestsDetect(t *testing.T) {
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
	}, func(ms []lang.Mutant) ([]lang.Mutant, string) {
		return ms, ""
	})

	if problem != "" || !slices.Equal(ranAdded, []lang.Mutant{a, b}) || !slices.Equal(kills, []lang.Mutant{a}) {
		t.Errorf("added tests ran %v, kills %v, problem %q; want a and b, a", ranAdded, kills, problem)
	}
}

// The kills are what the added tests detect, of the mutants no test of
// their own package detected (pass 1, #623): no run of the project's
// tests (pass 2) follows.
func TestKillsAreWhatAddedTestsDetect(t *testing.T) {
	kills, problem := Kills([]lang.Mutant{a, b}, func(lang.Mutant) []lang.Unit { return one }, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return []bool{true, false}, ""
	}, func(ms []lang.Mutant) ([]lang.Mutant, string) {
		t.Error("the project's tests ran (pass 2)")
		return ms, ""
	})

	if problem != "" || !slices.Equal(kills, []lang.Mutant{a}) {
		t.Errorf("kills %v, problem %q; want a", kills, problem)
	}
}

// When the added tests detect nothing, the old tests don't run.
func TestKillsNothingDetectedRunsNoOldTests(t *testing.T) {
	kills, problem := Kills([]lang.Mutant{a}, func(lang.Mutant) []lang.Unit { return one }, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return []bool{false}, ""
	}, func([]lang.Mutant) ([]lang.Mutant, string) {
		t.Error("the old tests ran")
		return nil, ""
	})

	if problem != "" || len(kills) != 0 {
		t.Errorf("kills %v, problem %q; want none", kills, problem)
	}
}

// A problem in either run is the result's problem.
func TestKillsProblems(t *testing.T) {
	units := func(lang.Mutant) []lang.Unit { return one }
	for _, tc := range []struct {
		name          string
		added, oldRun string
	}{
		{"added tests", "added failed", ""},
	} {
		_, problem := Kills([]lang.Mutant{a}, units, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
			if tc.added != "" {
				return nil, tc.added
			}
			return []bool{true}, ""
		}, func(ms []lang.Mutant) ([]lang.Mutant, string) {
			if tc.added != "" {
				t.Errorf("%s: the old tests ran after a problem", tc.name)
			}
			return nil, tc.oldRun
		})
		if want := tc.added + tc.oldRun; problem != want {
			t.Errorf("%s: problem %q, want %q", tc.name, problem, want)
		}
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
