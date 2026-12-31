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

// toySelected is toy that keeps the tests of each mutation run of only
// some tests.
type toySelected struct {
	toy.Toy
	mu    *sync.Mutex
	tests *[][]string
}

func (s toySelected) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*s.tests = append(*s.tests, tests)
	return s.Toy.TestsMutation(dir, funcs, tests, limit)
}

// A test edit's mutants run only the tests that ran their code (#497), on
// the tree after the edit: test_add and test_add_again for add, never
// test_other, which ran only its helper (toy's coverage run counts every
// function of the production files as run). A weakened test_add lets add's
// mutants escape; before the edit they run alone (#960), in no mutation
// run.
func TestOfMutatesWithTheTestsThatRanTheCode(t *testing.T) {
	calcTest := func(add string) string {
		return ". ./calc.toy\ntest_add() {\n" + add + "\n}\ntest_other() {\n\t[ \"$(one)\" = 1 ]\n}\none() {\n\techo 1\n}\n"
	}
	checked, weak := calcTest("\t[ \"$(add 2 3)\" = 5 ]"), calcTest("\tadd 2 3")
	again := ". ./calc.toy\ntest_add_again() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"
	for _, c := range []struct {
		name, file, content string
		files               map[string]string
		want                []string
		runs                int // mutation runs of only some tests; 0: any
	}{
		// test_other runs no production code: toy's coverage run counts every
		// production function as run by the changed tests.
		{"after the edit", "calc_test.toy", calcTest("\t[ \"$(add 2 3)\" -eq 5 ]"), map[string]string{"add_test.toy": again}, []string{"test_add", "test_add_again"}, 0},
		{"before the edit too", "calc_test.toy", weak, nil, []string{"test_add"}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			files := map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": checked,
			}
			for f, src := range c.files {
				files[f] = src
			}
			root := fixture.Committed(t, files)
			var runs [][]string
			l := toySelected{mu: &sync.Mutex{}, tests: &runs}

			v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, l, runner.LoadConfig(), root, c.file, c.content, judge.State{Result: lang.Green}, nil)

			if v.Cause == "todd-error" || len(runs) == 0 || c.runs != 0 && len(runs) != c.runs {
				t.Fatalf("verdict %v, runs %v; want mutation runs of only some tests", v, runs)
			}
			for _, tests := range runs {
				if !slices.Equal(tests, c.want) {
					t.Errorf("a mutation run of %v, want only %v (all runs: %v)", tests, c.want, runs)
				}
			}
		})
	}
}
