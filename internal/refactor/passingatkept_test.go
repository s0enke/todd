package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// keptRun is a plain run in which test_a fails and test_b passes.
type keptRun struct{}

func (keptRun) run(_ lang.Language, _ runner.Config, _ string, _ map[string]string, _ []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return lang.Red, "", map[lang.UnitID]bool{{".", "test_a"}: false, {".", "test_b"}: true}, ""
}

// In the confirmation phase a unit that passed while mapped and fails
// plainly on the copy is a problem: it names the changed files the copy
// could not set back, and the way out (#1589).
func TestPassingAtKeptNamesTheFilesNotSetBack(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}, {Package: ".", Test: "test_b"}}}

	_, _, problem := passingAtKeptBy(keptRun{}.run, []string{"data.txt", "conf.ini"}, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	want := "todd could not confirm the last green's kills: its test test_a fails in its copy with no mutant. These files changed since the last green and todd could not set them back: data.txt, conf.ini. Repeat the edit; if it fails again, put these files back to their content at the last green, finish the test edit, then change them again (#1589)"
	if problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}

// With no such files, the problem asks to repeat the edit (#1589).
func TestPassingAtKeptAsksToRepeatTheEdit(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}

	_, _, problem := passingAtKeptBy(keptRun{}.run, nil, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	want := "todd could not confirm the last green's kills: its test test_a fails in its copy with no mutant; repeat the edit (#1589)"
	if problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}

// keptTimedOutRun is a plain run that times out after test_a failed.
func keptTimedOutRun(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return lang.Amber, "timeout", map[lang.UnitID]bool{{".", "test_a"}: false}, ""
}

// A run that ends neither green nor red keeps the problem of #1505, also
// with a unit that failed before it ended (#1589).
func TestPassingAtKeptKeepsTheTimeoutProblem(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}

	_, _, problem := passingAtKeptBy(keptTimedOutRun, []string{"data.txt"}, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	want := "todd could not rerun the last green's tests plainly in its copy, to tell which of them fail there: the run ended timeout (#1505)"
	if problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}

// A unit that failed while mapped and fails plainly is left out, as in
// the first phase (#1505); a mutant left with no unit is not confirmed.
func TestPassingAtKeptLeavesOutAFailedUnitFailingPlainly(t *testing.T) {
	a, b := lang.Unit{Package: ".", Test: "test_a", Failed: true}, lang.Unit{Package: ".", Test: "test_b"}
	m1, m2 := lang.Mutant{ID: "m1"}, lang.Mutant{ID: "m2"}
	units := map[lang.Mutant][]lang.Unit{m1: {a}, m2: {a, b}}

	moved, _, problem := passingAtKeptBy(keptRun{}.run, []string{"data.txt"}, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m1, m2}, []lang.Mutant{m1, m2}, units)

	if problem != "" || len(moved) != 1 || moved[0] != m2 || len(units[m2]) != 1 || units[m2][0].Test != b.Test {
		t.Errorf("moved %v, units %v, problem %q; want m2 with test_b alone", moved, units, problem)
	}
}
