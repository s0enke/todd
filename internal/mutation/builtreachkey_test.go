package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A production file outside the reach leaves the key only if the listing
// says a build compiles it (#1389, fail closed): one no build compiles, as
// in testdata or an ignored dir, or no built files known, misses.
func TestPassOneMappedByKeysFilesNoBuildCompilesOnTheWholeTree(t *testing.T) {
	for _, tc := range []struct {
		name  string
		built map[string]bool
		hits  []string
	}{
		{"built", map[string]bool{"calc/calc.toy": true, "other/other.toy": true}, []string{"map pass one"}},
		{"not built", map[string]bool{"calc/calc.toy": true}, nil},
		{"no built files known", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if hits := builtReachKeyHits(t, tc.built); !slices.Equal(hits, tc.hits) {
				t.Errorf("store hits %v, want %v", hits, tc.hits)
			}
		})
	}
}

// builtReachKeyHits are the store hits of two mapped pass ones of calc's
// add, reaching calc alone, with built; other/other.toy changes between
// them.
func builtReachKeyHits(t *testing.T, built map[string]bool) []string {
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
	facts := SelectionFacts{
		Map:     lang.CoverageMap{Packages: map[string]string{"example/calc": "calc", "example/other": "other"}, Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}},
		Reach:   map[string]map[string]bool{"calc": {"calc": true}},
		Built:   built,
		MapTree: map[string]string{"calc/calc_test.toy": covcache.FileHash([]byte(". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"))},
	}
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
