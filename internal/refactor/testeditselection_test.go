package refactor

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// toySelection is toy that keeps the tests of each mutation run of only
// some tests.
type toySelection struct {
	toy.Toy
	mu    *sync.Mutex
	tests *[][]string
}

func (s toySelection) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A test edit's mutation run is the selection's choice (#1330): test_add
// ran add and a line outside every function, so it ran add, and only it
// runs the mutants, not the whole package.
func TestOfTestEditRunsTheSelectionsTests(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calcTest := func(check string) string {
		return "test_add() {\n\t. ./calc.toy\n\t[ \"$(add 2 3)\" " + check + " 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "base=0\nadd() {\n\techo $(($1 + $2 + base))\n}\n",
		"calc_test.toy": calcTest("="),
	})
	var runs [][]string
	l := toySelection{mu: &sync.Mutex{}, tests: &runs}

	v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, "calc_test.toy", calcTest("-eq"), judge.State{Result: lang.Green}, nil)

	if !slices.ContainsFunc(runs, func(ts []string) bool { return slices.Equal(ts, []string{"test_add"}) }) {
		t.Errorf("verdict %v, runs %v; want a mutation run of only test_add", v, runs)
	}
}
