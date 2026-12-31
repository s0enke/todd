package mutation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The root package keeps today's key (#1389): a production change
// outside its reach misses.
func TestPassOneMappedByKeysTheRootPackageOnTheWholeTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":        "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":   ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"other/other.toy": "one() {\n\techo 1\n}\n",
	})
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	cov := lang.CoverageMap{Packages: map[string]string{"example": ".", "example/other": "other"}, Units: []lang.Unit{{Package: "example", Test: "test_add", Read: &lang.Reads{}}}}
	facts := SelectionFacts{
		Reach: map[string]map[string]bool{".": {".": true}},
		Built: map[string]bool{"calc.toy": true, "other/other.toy": true},
	}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, k, BoundSelection(testruntest.MapOf(cov), k, c, root, nil, facts), c, root, map[string]string{}, func(lang.Mutant) bool {
			return true
		}); problem != "" {
			t.Fatal(problem)
		}
	}
	check()
	if err := os.WriteFile(filepath.Join(root, "other/other.toy"), []byte("one() {\n\techo 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	check()

	if hits := storeHits(t, c.Metrics); len(hits) != 0 {
		t.Errorf("store hits %v, want none: the root package's answer is keyed on the whole tree", hits)
	}
}
