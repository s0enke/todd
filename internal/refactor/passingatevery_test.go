package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// everyRun is a plain run in which test_a fails and test_b passes; it
// keeps the units it was given.
type everyRun struct{ ran []lang.Unit }

func (r *everyRun) run(_ lang.Language, _ runner.Config, _ string, _ map[string]string, units []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	r.ran = append(r.ran, units...)
	return lang.Red, "", map[lang.UnitID]bool{{".", "test_a"}: false, {".", "test_b"}: true}, ""
}

// With every, each unit runs plainly on the last green's copy, also one
// that passed while mapped, and one that fails there is left out; a
// mutant left with no unit is not confirmed (#1589). The confirmation
// phase makes such a unit a problem first (passingAtKeptBy).
func TestPassingAtEveryLeavesOutAUnitFailingPlainly(t *testing.T) {
	a, b := lang.Unit{Package: ".", Test: "test_a"}, lang.Unit{Package: ".", Test: "test_b"}
	m1, m2 := lang.Mutant{ID: "m1"}, lang.Mutant{ID: "m2"}
	units := map[lang.Mutant][]lang.Unit{m1: {a}, m2: {a, b}}
	r := &everyRun{}

	moved, from, problem := passingAtEveryBy(r.run, true, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m1, m2}, []lang.Mutant{{ID: "f1"}, {ID: "f2"}}, units)

	if problem != "" || len(r.ran) != 2 || len(moved) != 1 || moved[0] != m2 || len(from) != 1 || from[0].ID != "f2" || len(units[m2]) != 1 || units[m2][0].Test != b.Test {
		t.Errorf("ran %v, moved %v, from %v, units %v, problem %q; want test_a and test_b run, m2 from f2 with test_b alone", r.ran, moved, from, units, problem)
	}
}

// In the first phase the plain run runs only when a unit failed while
// mapped: with none, nothing runs and every mutant stays.
func TestPassingAtFirstPhaseRunsNothingWithoutAFailedUnit(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}
	r := &everyRun{}

	moved, _, problem := passingAtEveryBy(r.run, false, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || len(r.ran) != 0 || len(moved) != 1 || len(units[m]) != 1 {
		t.Errorf("ran %v, moved %v, units %v, problem %q; want nothing run and m with test_a", r.ran, moved, units, problem)
	}
}
