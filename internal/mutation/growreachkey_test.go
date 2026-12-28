package mutation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A reach that grows takes in the files it grows by (#1389): once calc's
// tests import other, an answer stored while other was outside the reach
// misses, with other's file changed as here or not, as other's file joins
// the key.
func TestPassOneMappedByKeysAGrownReachOnItsNewFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"other/other.toy":    "one() {\n\techo 1\n}\n",
	})
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	check := func(reach map[string]bool) {
		facts := SelectionFacts{
			Map:     lang.CoverageMap{Packages: map[string]string{"example/calc": "calc", "example/other": "other"}, Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}},
			Reach:   map[string]map[string]bool{"calc": reach},
			Built:   map[string]bool{"calc/calc.toy": true, "other/other.toy": true},
			MapTree: map[string]string{"calc/calc_test.toy": covcache.FileHash([]byte(". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"))},
		}
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(git.Adapter{}, targets, k, NewSelection(k, c, root, facts), c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	check(map[string]bool{"calc": true})
	if err := os.WriteFile(filepath.Join(root, "other/other.toy"), []byte("one() {\n\techo 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	check(map[string]bool{"calc": true, "other": true})

	if hits := storeHits(t, c.Metrics); len(hits) != 0 {
		t.Errorf("store hits %v, want none: other's file joins the key once the reach grows", hits)
	}
}
