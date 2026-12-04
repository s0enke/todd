package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A production edit on a red tree runs its affected tests once, with
// coverage, as on green (Q91, #990): the coverage run's per-unit results
// are the tree's, so Q67 still sees a test the edit breaks. Affected tests
// that are all gone run every test; without a map every test runs in the
// coverage run.
func TestRedEditOneCoverageRun(t *testing.T) {
	failed := "ran calc.toy 1\nran calc.toy 2\nran calc.toy 3\nfail test_add\n"
	sibling := "ran calc.toy 1\npass test_other\n"
	for _, c := range []struct {
		name     string
		withMap  bool
		cov      string
		result   lang.Result
		runs     []string
		breaksIt bool
	}{
		{"an affected unit fails", true, failed, lang.Red, []string{"dirty", "map"}, true},
		{"affected tests gone", true, sibling, lang.Green, []string{"dirty", "map", "all"}, false},
		{"no map", false, failed, lang.Red, []string{"dirty", "map"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if c.withMap {
				if s, problem := Before(toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root); problem != "" || s.Result != lang.Green {
					t.Fatalf("before: %v %q", s.Result, problem)
				}
				if err := os.Remove(log); err != nil {
					t.Fatal(err)
				}
			}

			s, problem := State(toyCanned{dirty: toyNone, all: toyGreen, cov: c.cov, log: log}, config(), root, map[string]string{"calc.toy": toySub}, true)

			if got := runs(t, log); problem != "" || s.Result != c.result || !slices.Equal(got, c.runs) {
				t.Errorf("got %v %q, runs %v; want %v, runs %v", s.Result, problem, got, c.result, c.runs)
			}
			add := [2]string{".", "test_add"}
			before := judge.State{Result: lang.Red, Units: map[[2]string]bool{add: true}}
			if o := judge.Transition(lang.Production, before, s); c.breaksIt && (s.Units[add] || o.Verdict.Cause != "breaks-passing-test") {
				t.Errorf("units %v, verdict %q; want test_add failed, breaks-passing-test", s.Units, o.Verdict.Cause)
			}
		})
	}
}
