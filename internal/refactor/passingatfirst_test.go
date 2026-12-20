package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// firstRun is a plain run in which test_a fails; it keeps the units it
// was given.
type firstRun struct{ ran []lang.Unit }

func (r *firstRun) run(_ lang.Language, _ runner.Config, _ string, _ map[string]string, units []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	r.ran = append(r.ran, units...)
	return lang.Red, "", map[lang.UnitID]bool{{".", "test_a"}: false}, ""
}

// In the first phase, with files the copy kept as on disk, a unit that
// passed while mapped runs plainly too, and one that fails there is
// #1589's problem naming those files: its mutants do not count as held at
// the last green (#1632).
func TestPassingAtFirstWithKeptFilesNamesThem(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}
	r := &firstRun{}

	_, _, problem := passingAtFirstBy(r.run, []string{"data.txt"}, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	want := "todd could not confirm the last green's kills: its test test_a fails in its copy with no mutant. These files changed since the last green and todd could not set them back: data.txt. Repeat the edit; if it fails again, put these files back to their content at the last green, finish the test edit, then change them again (#1589)"
	if problem != want {
		t.Errorf("problem %q; want %q", problem, want)
	}
}

// With no kept file, the first phase runs only the units that failed while
// mapped, as before: none here, so nothing runs (#1632).
func TestPassingAtFirstWithoutKeptFilesRunsNothing(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}
	r := &firstRun{}

	moved, _, problem := passingAtFirstBy(r.run, nil, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || len(r.ran) != 0 || len(moved) != 1 {
		t.Errorf("ran %v, moved %v, problem %q; want nothing run and m kept", r.ran, moved, problem)
	}
}
