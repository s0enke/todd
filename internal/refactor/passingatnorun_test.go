package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// countedRun counts its calls; each passes.
type countedRun struct{ calls int }

func (r *countedRun) run(lang.Language, runner.Config, string, map[string]string, []lang.Unit) (lang.Result, string, map[lang.UnitID]bool, string) {
	r.calls++
	return lang.Green, "", map[lang.UnitID]bool{}, ""
}

// With no unit to run, the plain run is not called at all: given no
// units, it would run every unit (#1554). Each mutant stays, with the
// mutant it was moved from.
func TestPassingAtEveryCallsNoRunWithoutAUnit(t *testing.T) {
	m, f := lang.Mutant{ID: "m"}, lang.Mutant{ID: "f"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}
	r := &countedRun{}

	moved, from, problem := passingAtEveryBy(r.run, false, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{f}, units)

	if problem != "" || r.calls != 0 || !slices.Equal(moved, []lang.Mutant{m}) || !slices.Equal(from, []lang.Mutant{f}) {
		t.Errorf("%d calls, moved %v from %v, problem %q; want no call and m from f", r.calls, moved, from, problem)
	}
}
