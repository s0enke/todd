package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// parentFailedRun is a plain run in which TestP fails before it runs its
// data sets, so they have no result of their own (#1632).
func parentFailedRun(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	return lang.Red, "", map[lang.UnitID]bool{{".", "TestP"}: false}, ""
}

// In the confirmation phase a data set that passed while mapped, and whose
// parent fails plainly on the copy before it runs, is #1589's problem: it
// does not stay to confirm a kill (#1632).
func TestPassingAtKeptNamesADataSetWhoseParentFails(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "TestP/one"}}}

	_, _, problem := passingAtKeptBy(parentFailedRun, []string{"data.txt"}, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	want := "todd could not confirm the last green's kills: its test TestP/one fails in its copy with no mutant. These files changed since the last green and todd could not set them back: data.txt. Repeat the edit; if it fails again, put these files back to their content at the last green, finish the test edit, then change them again (#1589)"
	if problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}

// A data set that failed while mapped, whose parent fails plainly before
// it runs, is left out, as one with a failure of its own is (#1505, #1632).
func TestPassingAtLeavesOutAFailedDataSetWhoseParentFails(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "TestP/one", Failed: true}}}

	moved, _, problem := passingAtEveryBy(parentFailedRun, false, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || len(moved) != 0 {
		t.Errorf("moved %v, problem %q; want none", moved, problem)
	}
}
