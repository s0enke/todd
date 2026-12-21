package added

import (
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// recorded is toy that keeps the units of each run of named units.
type recorded struct {
	toy.Toy
	mu   *sync.Mutex
	runs *[][]lang.Unit
}

func (r recorded) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.runs = append(*r.runs, units)
	return r.Toy.UnitsCommand(limit, units)
}

// An edit that only adds tests runs them alone on the mutants of the code
// they ran, and the old tests only on what they detect (#445): the weak
// test_double, which runs double too, never shares a run with the added
// test_twice. The kills stay Q58's.
func TestOfRunsAddedTestsAlone(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := ". ./calc.toy\ntest_double() {\n\tdouble 2\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "double() {\n\techo $(($1 * 2))\n}\n",
		"calc_test.toy": old,
	})
	var runs [][]lang.Unit
	l := recorded{mu: &sync.Mutex{}, runs: &runs}

	kills, problem := Of(base.MapsFor, base.Kept, git.Adapter{}, l, runner.LoadConfig(), root, "calc_test.toy", old+"test_twice() {\n\t[ \"$(double 3)\" = 6 ]\n}\n")

	if problem != "" || len(kills) == 0 {
		t.Fatalf("kills %v, problem %q; want test_twice's kills", kills, problem)
	}
	for _, units := range runs {
		if len(units) > 1 {
			t.Errorf("a run of %v: want the added test alone, the old one only on what it detects", units)
		}
	}
}

// A coverage map that fails is a problem, never a verdict without kills:
// here a toy file does not build.
func TestOfCoverageMapFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "double() {\n"})

	kills, problem := Of(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", ". ./calc.toy\ntest_new() {\n\t:\n}\n")

	if problem == "" {
		t.Errorf("kills %v; want a problem: no coverage map of a project that does not build", kills)
	}
}
