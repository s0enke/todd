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

// Code a package's tests run without linking it, as a program they start,
// keeps today's key (#1389): a unit of the package that ran a file outside
// the reach, or failed while mapped, misses on a change outside the reach.
// Another package's unit that ran it does not count.
func TestPassOneMappedByKeysTestsThatRunCodeOutsideTheReachOnTheWholeTree(t *testing.T) {
	for _, tc := range []struct {
		name string
		cov  lang.CoverageMap
		hits int
	}{
		{"a unit ran a file outside the reach", lang.CoverageMap{Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}, Ran: []lang.Block{{File: "other/other.toy", From: 2, To: 2}}}}}, 0},
		{"a unit ran a file in the reach", lang.CoverageMap{Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}, Ran: []lang.Block{{File: "calc/calc.toy", From: 2, To: 2}}}}}, 1},
		{"another package's unit ran it", lang.CoverageMap{Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}, {Package: "example/other", Test: "test_one", Ran: []lang.Block{{File: "other/other.toy", From: 2, To: 2}}}}}, 1},
		{"an embedded file, as the reach holds what a copy of it runs (#1913)", lang.CoverageMap{Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}, Unseen: []string{"other/other.toy"}}, 1},
		{"a unit failed while mapped, so what it ran is unknown (#1913)", lang.CoverageMap{Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}, Failed: true}}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if hits := childReachKeyHits(t, tc.cov); len(hits) != tc.hits {
				t.Errorf("store hits %v, want %d", hits, tc.hits)
			}
		})
	}
}

// childReachKeyHits are the store hits of two mapped pass ones of calc's
// add, reaching calc alone, on cov with its packages; other/other.toy
// changes between them.
func childReachKeyHits(t *testing.T, cov lang.CoverageMap) []string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\n. ../other/other.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"other/other.toy":    "one() {\n\techo 1\n}\n",
	})
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	cov.Packages = map[string]string{"example/calc": "calc", "example/other": "other"}
	mapTree := map[string]string{"calc/calc_test.toy": covcache.FileHash([]byte(". ./calc.toy\n. ../other/other.toy\ntest_add() {\n\tadd 2 3\n}\n"))}
	facts := SelectionFacts{Map: cov, Reach: map[string]map[string]bool{"calc": {"calc": true}}, Built: map[string]bool{"calc/calc.toy": true, "other/other.toy": true}, MapTree: mapTree}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(git.Adapter{}, targets, k, NewSelection(k, c, root, facts), c, root, map[string]string{}, func(lang.Mutant) bool { return true }); problem != "" {
			t.Fatal(problem)
		}
	}
	check()
	if err := os.WriteFile(filepath.Join(root, "other/other.toy"), []byte("one() {\n\techo 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check()
	return storeHits(t, c.Metrics)
}
