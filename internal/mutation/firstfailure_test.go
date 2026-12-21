package mutation

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// firstFailures is toy with a run of units that stops at the first failing
// test (lang.FailFast), as Go's does: here toy's run, counted.
type firstFailures struct {
	toy.Toy
	n *atomic.Int32
}

func (f firstFailures) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	f.n.Add(1)
	return f.UnitsCommand(limit, units)
}

// hiding is a language adapter that wraps another for its mutation run, as
// diff mode or the test selection do: it has none of its optional
// interfaces.
type hiding struct{ lang.Language }

// A mutant's runs only ask whether any test fails: pass 2 and Q71's runs
// stop at the first failing test (Q80).
func TestMutantRunsStopAtFirstFailure(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	m := lang.Mutant{ID: "add-gone", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	l, c := firstFailures{n: &atomic.Int32{}}, runner.LoadConfig()

	left, problem := SurvivingAllTests(base.MapsFor, base.Kept, git.Adapter{}, l, c, root, map[string]string{}, []lang.Mutant{m})
	if problem != "" || len(left) != 0 || l.n.Load() == 0 {
		t.Errorf("pass 2: survivors %v, problem %q, %d runs that stop at the first failure; want none, some", left, problem, l.n.Load())
	}
	l.n.Store(0)
	caught, problem := Caught(git.Adapter{}, l, c, nil, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}}
	})
	if problem != "" || !slices.Equal(caught, []bool{true}) || l.n.Load() == 0 {
		t.Errorf("Q71: caught %v, problem %q, %d runs that stop at the first failure; want caught, some", caught, problem, l.n.Load())
	}
}
