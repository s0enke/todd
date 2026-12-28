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

// vendoredMapped is mapped with its dependencies in vendor/.
type vendoredMapped struct{ mapped }

func (vendoredMapped) Vendor() (dir, lock string) { return "vendor", "vendor.lock" }

// A file in the adapter's vendor folder stays in the key whatever Built
// says (#1389, D3): a change there misses, outside the reach too.
func TestPassOneMappedByKeysVendoredFilesOnTheWholeTree(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n",
		"vendor/lib/lib.toy": "one() {\n\techo 1\n}\n",
	})
	add := removed("calc/calc.toy", 2, "\techo $(($1 + $2))")
	k := vendoredMapped{mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: filepath.Join(t.TempDir(), "runs")}}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 10*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	facts := SelectionFacts{
		Map:     lang.CoverageMap{Packages: map[string]string{"example/calc": "calc"}, Units: []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{}}}},
		Reach:   map[string]map[string]bool{"calc": {"calc": true}},
		Built:   map[string]bool{"calc/calc.toy": true, "vendor/lib/lib.toy": true},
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
	if err := os.WriteFile(filepath.Join(root, "vendor/lib/lib.toy"), []byte("one() {\n\techo 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	check()

	if hits := storeHits(t, c.Metrics); len(hits) != 0 {
		t.Errorf("store hits %v, want none: a vendored file is keyed whatever the reach", hits)
	}
}
