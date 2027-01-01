package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// Pass one runs only the functions that no earlier check of the same tree
// answered (#1596). A checkpoint has no store (#1834): it runs each function.
func TestPassOneTakesTheAnswersOfAnEarlierCheck(t *testing.T) {
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	sub := removed("calc.toy", 5, "\techo $(($1 - $2))")
	for name, tc := range map[string]struct {
		store bool
		want  []string // the runs of a check of add, and then of a check of add and sub
		hits  int
	}{
		"the check of an edit": {true, []string{"mutation+add", "mutation+sub"}, 1},
		"a checkpoint":         {false, []string{"mutation+add", "mutation+add+sub"}, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
			})
			k := mapped{
				killed:  map[string][]lang.Mutant{"add": nil, "sub": {sub}},
				escaped: map[string][]lang.Mutant{"add": {add}},
				log:     filepath.Join(t.TempDir(), "runs.log"),
			}
			var heard domaineventtest.Memory
			c := runner.ConfigFrom(nil)
			c.TestTimeout, c.MutationTimeout = time.Minute, time.Minute
			c.Cache, c.Events = t.TempDir(), &heard

			for _, funcs := range [][]string{{"add"}, {"add", "sub"}} {
				if tc.store {
					c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				}
				left, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: funcs}}, k, plainSelection(k, c, root), c, root, map[string]string{}, func(lang.Mutant) bool {
					return true
				})
				if problem != "" {
					t.Fatal(problem)
				}
				if len(left) != 1 || left[0].Line != add.Line {
					t.Errorf("check of %q: survivors %+v; want the one of add", funcs, left)
				}
			}

			hits := 0
			for _, e := range heard.Events() {
				if _, ok := e.(domainevent.DetectionMapHit); ok {
					hits++
				}
			}
			if got := runLines(t, k.log); !slices.Equal(got, tc.want) || hits != tc.hits {
				t.Errorf("runs %q with %d hits; want %q with %d", got, hits, tc.want, tc.hits)
			}
		})
	}
}
