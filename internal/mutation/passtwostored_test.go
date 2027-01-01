package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Pass two asks the detection map once for each mutant, and each question is
// one event: a miss, or a hit when an earlier check kept an answer (#1596).
// Without a store, as in a checkpoint (#1834), there is no question.
func TestPassTwoAsksTheMapOncePerMutant(t *testing.T) {
	one := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	two := lang.Mutant{ID: "m2", File: "calc.toy", Line: 2, Mutator: "statement/other", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+true\n"}
	cov := lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
		Packages: map[string]string{".": "."},
	}
	for name, tc := range map[string]struct {
		store bool
		want  []string // of a check of one, and then of a check of both
	}{
		"the check of an edit": {true, []string{"miss m1", "hit m1", "miss m2"}},
		"a checkpoint":         {false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
			})
			k := passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}
			var heard domaineventtest.Memory
			c := runner.ConfigFrom(nil)
			c.Cache, c.Events = t.TempDir(), &heard

			for _, mutants := range [][]lang.Mutant{{one}, {one, two}} {
				if tc.store {
					c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				}
				if _, _, problem := DetectedIn(git.Adapter{}, k, c, root, map[string]string{}, mutants, cov); problem != "" {
					t.Fatal(problem)
				}
			}

			var got []string
			for _, e := range heard.Events() {
				switch e := e.(type) {
				case domainevent.StoreMissOfMutant:
					got = append(got, "miss "+e.Mutant)
				case domainevent.StoreHitOfMutant:
					if e.Store == "map pass two" {
						got = append(got, "hit "+e.Mutant)
					}
				}
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("questions %q; want %q", got, tc.want)
			}
		})
	}
}
