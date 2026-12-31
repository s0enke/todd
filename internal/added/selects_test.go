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

// selected is toy that keeps the tests of each mutation run of only some
// tests.
type selected struct {
	toy.Toy
	mu    *sync.Mutex
	tests *[][]string
}

func (s selected) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

// An edit that only adds a test looks for mutants no test detected before
// with only the tests that ran their code (#497): test_add, not test_sub,
// and not the added test_add_again, which was not there before (#2126).
func TestOfMutatesWithTheTestsThatRanTheCode(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": old,
	})
	var runs [][]string
	l := selected{mu: &sync.Mutex{}, tests: &runs}

	_, problem := Of(runwire.Broker, git.Adapter{}, l, runner.LoadConfig(), root, "calc_test.toy", old+"test_add_again() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")

	if problem != "" || len(runs) == 0 {
		t.Fatalf("runs %v, problem %q; want mutation runs of only some tests", runs, problem)
	}
	for _, tests := range runs {
		if !slices.Equal(tests, []string{"test_add"}) {
			t.Errorf("a mutation run of %v, want only test_add", tests)
		}
	}
}
