package added

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// selectionSeen is toy that keeps the tests of each mutation run of only
// some tests.
type selectionSeen struct {
	toy.Toy
	mu    *sync.Mutex
	tests *[][]string
}

func (s selectionSeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

// Of's mutation runs are the selection's choice (#1330): test_add ran add
// and a line outside every function, so it ran add; only it runs add's
// mutants, not test_sub, and not the added test, which the tree before the
// edit does not have (#2126).
func TestOfRunsTheSelectionsTests(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := ". ./calc.toy\ntest_add() {\n\t. ./calc.toy\n\tadd 2 3\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "base=0\nadd() {\n\techo $(($1 + $2 + base))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": old,
	})
	var runs [][]string
	l := selectionSeen{mu: &sync.Mutex{}, tests: &runs}

	_, problem := Of(runwire.Broker, git.Adapter{}, l, runner.LoadConfig(), root, "calc_test.toy", old+"test_add_again() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")

	if problem != "" || len(runs) == 0 || slices.ContainsFunc(runs, func(ts []string) bool { return !slices.Equal(ts, []string{"test_add"}) }) {
		t.Errorf("runs %v, problem %q; want mutation runs of only test_add", runs, problem)
	}
}
