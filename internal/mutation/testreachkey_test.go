package mutation

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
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

// A test file that the edit changes or adds, in the dir of the package or in
// a dir of its reach, keeps the key of the whole tree (#1389). The check
// compares the edit with the file on disk, and does not ask of which tree the
// map is (#2184).
func TestPassOneMappedByKeysATestFileThatTheEditChangesOnTheWholeTree(t *testing.T) {
	calcTest := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	inCalc, inLib := map[string]bool{"calc": true}, map[string]bool{"calc": true, "lib": true}
	for _, tc := range []struct {
		name  string
		reach map[string]bool
		files map[string]string
		edit  map[string]string
		hits  []string
	}{
		{"the map's tests", inCalc, nil, nil, []string{"map pass one"}},
		{"the edit changes a test", inCalc, nil, map[string]string{"calc/calc_test.toy": ". ./calc.toy\n. ../other/other.toy\n" + calcTest[len(". ./calc.toy\n"):]}, nil},
		{"the edit adds a test file", inCalc, nil, map[string]string{"calc/more_test.toy": "test_more() {\n\t:\n}\n"}, nil},
		{"the edit writes the map's test again", inCalc, nil, map[string]string{"calc/calc_test.toy": calcTest}, []string{"map pass one"}},
		{"the reach's tests are the map's", inLib, map[string]string{"lib/lib_test.toy": "test_two() {\n\ttwo\n}\n"}, nil, []string{"map pass one"}},
		{"the edit changes a test of the reach", inLib, map[string]string{"lib/lib_test.toy": "test_two() {\n\ttwo\n}\n"}, map[string]string{"lib/lib_test.toy": "test_two() {\n\techo 2\n}\n"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if hits := testReachKeyHits(t, tc.reach, tc.files, tc.edit); !slices.Equal(hits, tc.hits) {
				t.Errorf("store hits %v, want %v", hits, tc.hits)
			}
		})
	}
}

// testReachKeyHits are the store hits of two mapped pass ones of calc's
// add with reach, files added to the tree and the edit (one file or none);
// other/other.toy changes between them.
func testReachKeyHits(t *testing.T, reach map[string]bool, files, edit map[string]string) []string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tree := map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"lib/lib.toy":        "two() {\n\techo 2\n}\n",
		"other/other.toy":    "one() {\n\techo 1\n}\n",
	}
	maps.Copy(tree, files)
	root := fixture.Committed(t, tree)
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	cov := lang.CoverageMap{Packages: map[string]string{"example/calc": "calc", "example/lib": "lib", "example/other": "other"}, Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}}
	facts := SelectionFacts{
		Reach: map[string]map[string]bool{"calc": reach},
		Built: map[string]bool{"calc/calc.toy": true, "lib/lib.toy": true, "other/other.toy": true},
	}
	for file, content := range edit {
		facts.File, facts.Content = file, content
	}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
		if _, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, k, BoundSelection(testruntest.MapOf(cov), k, c, root, edit, facts), c, root, maps.Clone(edit), func(lang.Mutant) bool {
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
	return storeHits(t, c.Metrics)
}
