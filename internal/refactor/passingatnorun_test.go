package refactor

import (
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
// units, it would run every unit (#1554).
func TestPassingAtEveryCallsNoRunWithoutAUnit(t *testing.T) {
	m := lang.Mutant{ID: "m"}
	units := map[lang.Mutant][]lang.Unit{m: {{Package: ".", Test: "test_a"}}}
	r := &countedRun{}

	moved, _, problem := passingAtEveryBy(r.run, false, toy.Toy{}, headConfig(), t.TempDir(), []lang.Mutant{m}, []lang.Mutant{m}, units)

	if problem != "" || r.calls != 0 || len(moved) != 1 {
		t.Errorf("%d calls, moved %v, problem %q; want no call and m moved", r.calls, moved, problem)
	}
}
