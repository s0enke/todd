package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A detection map answer is keyed on what its package's tests reach
// (#1389): a production change in a package they don't import keeps it.
// A change in the reach, a non-code file's change, or no reach known
// misses as before.
func TestPassOneMappedByKeysAnswersOnTheReach(t *testing.T) {
	inCalc := map[string]map[string]bool{"calc": {"calc": true}}
	for _, tc := range []struct {
		name   string
		reach  map[string]map[string]bool
		change string
		hits   []string
	}{
		{"production outside the reach", inCalc, "other/other.toy", []string{"map pass one"}},
		{"production in the reach", inCalc, "calc/util.toy", nil},
		{"a non-code file", inCalc, "other/README", nil},
		{"no reach known", nil, "other/other.toy", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if hits := reachKeyHits(t, tc.reach, tc.change); !slices.Equal(hits, tc.hits) {
				t.Errorf("store hits %v, want %v", hits, tc.hits)
			}
		})
	}
}

// reachKeyHits are the store hits of two mapped pass ones of calc's add
// with reach, change rewritten between them.
func reachKeyHits(t *testing.T, reach map[string]map[string]bool, change string) []string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/util.toy":      "two() {\n\techo 2\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"other/other.toy":    "one() {\n\techo 1\n}\n",
		"other/README":       "one\n",
	})
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	facts := SelectionFacts{
		Map:     lang.CoverageMap{Packages: map[string]string{"example/calc": "calc", "example/other": "other"}},
		Reach:   reach,
		Built:   map[string]bool{"calc/calc.toy": true, "calc/util.toy": true, "other/other.toy": true},
		MapTree: map[string]string{"calc/calc_test.toy": covermap.FileHash([]byte(". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"))},
	}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(base.Kept, git.Adapter{}, targets, k, NewSelection(k, c, root, facts), c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	check()
	if err := os.WriteFile(filepath.Join(root, change), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check()
	return storeHits(t, c.Metrics)
}
