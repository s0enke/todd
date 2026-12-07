package lost

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A lost mutant stays lost only if the tests before the edit catch it again
// in todd's own runs (#410): mutago counts a timeout as a kill. Here a
// catches again, b passes (its kill was a timeout), and c has no tests to
// run, so mutago's kill stands without a run.
func TestConfirmedRerunsTheLost(t *testing.T) {
	a := lang.Mutant{File: "calc.go", Line: 4, Mutator: "statement/remove"}
	b := lang.Mutant{File: "calc.go", Line: 8, Mutator: "statement/remove"}
	c := lang.Mutant{File: "calc.go", Line: 12, Mutator: "statement/remove"}
	tests := map[lang.Mutant][]lang.Unit{
		a: {{Package: "example.com/calc", Test: "TestA"}},
		b: {{Package: "example.com/calc", Test: "TestB"}},
	}
	var ran []lang.Mutant

	got, problem := Confirmed([]lang.Mutant{b, a, c}, func(m lang.Mutant) []lang.Unit { return tests[m] }, func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		ran = ms
		hit := make([]bool, len(ms))
		for i, m := range ms {
			u := units(m)
			hit[i] = m == a && len(u) == 1 && u[0].Test == "TestA"
		}
		return hit, ""
	})

	if problem != "" || !slices.Equal(got, []lang.Mutant{a, c}) {
		t.Errorf("confirmed %v, problem %q; want %v and %v", got, problem, a, c)
	}
	if !slices.Equal(ran, []lang.Mutant{b, a}) {
		t.Errorf("ran %v again, want only %v and %v: c has no tests", ran, b, a)
	}
}

// A rerun that can't be judged is a problem, never a confirmed or dropped
// loss.
func TestConfirmedRerunProblem(t *testing.T) {
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "statement/remove"}

	got, problem := Confirmed([]lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestA"}}
	}, func([]lang.Mutant, func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return nil, "todd could not run the tests"
	})

	if problem != "todd could not run the tests" || got != nil {
		t.Errorf("confirmed %v, problem %q; want none and the rerun's problem", got, problem)
	}
}

// The lost mutants of a test edit, detected before it (was) and missed after
// it, run again with the tests of the edited package from the coverage map,
// as the mutation tool ran them; the others don't run. Here b catches again,
// a does not, c was detected before but not missed, d missed but never
// detected.
func TestRerunLostWithPackageTests(t *testing.T) {
	a := lang.Mutant{File: "calc/calc.go", Line: 4, Mutator: "statement/remove"}
	b := lang.Mutant{File: "calc/calc.go", Line: 8, Mutator: "statement/remove"}
	c := lang.Mutant{File: "calc/calc.go", Line: 12, Mutator: "statement/remove"}
	d := lang.Mutant{File: "calc/calc.go", Line: 16, Mutator: "statement/remove"}
	cov := lang.CoverageMap{
		Units:    []lang.Unit{{Package: "example.com/calc", Test: "TestA"}, {Package: "example.com/other", Test: "TestO"}},
		Packages: map[string]string{"example.com/calc": "calc", "example.com/other": "other"},
	}
	ran := map[lang.Mutant]bool{}
	var tests []string

	got, problem := Rerun(map[lang.Mutant]bool{a: true, b: true, d: true}, map[lang.Mutant]bool{a: true, b: true, c: true}, cov, "calc", func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		hit := make([]bool, len(ms))
		for i, m := range ms {
			ran[m] = true
			for _, u := range units(m) {
				tests = append(tests, u.Test)
			}
			hit[i] = m == b
		}
		return hit, ""
	})

	if problem != "" || len(got) != 1 || !got[b] {
		t.Errorf("lost %v, problem %q; want only %v", got, problem, b)
	}
	if len(ran) != 2 || !ran[a] || !ran[b] {
		t.Errorf("ran %v again, want only the lost %v and %v", ran, a, b)
	}
	if !slices.Equal(tests, []string{"TestA", "TestA"}) {
		t.Errorf("ran with %v, want TestA for each: the package's tests only", tests)
	}
}
