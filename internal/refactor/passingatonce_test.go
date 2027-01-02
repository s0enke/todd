package refactor

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// timedToy is toy that reports its one package's time, so a units run
// logs its "package time" line.
type timedToy struct{ toy.Toy }

func (timedToy) PackageTimes([]byte) map[string]lang.PackageTime {
	return map[string]lang.PackageTime{".": {Passed: true}}
}

// A failed unit that several mutants share runs plainly as one unit: its
// map time counts once in the run's expected time (roborev 1438, Q83).
func TestPassingAtRunsSharedUnitOnce(t *testing.T) {
	tree := passingAtTree(t, "test_a() {\n\t:\n}\n")
	c := headConfig()
	heard := hear(&c)
	u := lang.Unit{Package: ".", Test: "test_a", Failed: true, Elapsed: 100 * time.Millisecond}
	m1, m2 := lang.Mutant{ID: "m1"}, lang.Mutant{ID: "m2"}
	units := map[lang.Mutant][]lang.Unit{m1: {u}, m2: {u}}

	_, _, problem := passingAt(timedToy{}, c, tree, []lang.Mutant{m1, m2}, []lang.Mutant{m1, m2}, units)

	timed := eventsOf[domainevent.PackageTimed](heard)
	if problem != "" || !slices.ContainsFunc(timed, func(p domainevent.PackageTimed) bool { return p.ExpectedMs == int64(100) }) {
		t.Errorf("problem %q, package times %+v; want one of 100 ms expected", problem, timed)
	}
}
