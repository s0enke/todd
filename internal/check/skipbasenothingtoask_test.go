package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// With no unit failing after the step but the changed test's own, which is
// not broken (#1207), the skip base has nothing to answer: no test runs in
// its tree.
func TestSkipBaseRunsNothingWithNothingToAsk(t *testing.T) {
	for name, units := range map[string]map[lang.UnitID]bool{
		"none failing":            {{".", "test_add"}: true},
		"only the changed test's": {{".", "test_add"}: false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the cache dir on macOS: not the user's
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
			})
			if err := base.Skipped(git.Adapter{}, toy.Toy{}, root); err != nil {
				t.Fatal(err)
			}
			if err := runwire.Kept.SaveHead(root, covermap.Taken{Map: lang.CoverageMap{Packages: map[string]string{".": "."}}}); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"}
			log := filepath.Join(t.TempDir(), "runs")

			v, ok := brokenSinceSkipBase(runwire.Kept, git.Adapter{}, runsLogged{log: log}, skipBaseConfig(), root, files, judge.State{Result: lang.Red, Units: units})

			runs, _ := os.ReadFile(log) // no run: no file
			if ok || len(runs) > 0 {
				t.Errorf("got %+v, %v, runs %q; want not broken and no run", v, ok, runs)
			}
		})
	}
}
