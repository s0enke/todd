package mutation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The check of a package without tests (#2130) reads no test file. An edit of
// a test file of another package keeps the stored report: neither the listing
// nor the helper runs again. An edit of a production file does not keep it. An
// edit of a plain file of a testing helper (Q104) does not keep it either:
// that file is test code, but the type check can read it.
func TestPassOneCheckOfAPackageWithoutTestsIsStoredByItsProductionCode(t *testing.T) {
	const (
		testEdit       = ". ./calc/calc.toy\ntest_e2e() {\n\t[ \"$(add 2 2)\" = 4 ]\n}\n"
		productionEdit = "add() {\n\tx=$1\n\techo $((x + $2))\n}\n# more\n"
		utilEdit       = "twice() {\n\techo $(($1 * 2))\n}\n"
	)
	for name, c := range map[string]struct {
		helpers []string          // the dirs of the testing helpers
		disk    map[string]string // the edit, if it is in the tree
		files   map[string]string // the edit, if it is in the run's files
		runs    int               // of the listing and of the helper, in two checks
	}{
		"a test file in the tree":              {disk: map[string]string{"e2e/e2e_test.toy": testEdit}, runs: 1},
		"a test file in the run's files":       {files: map[string]string{"e2e/e2e_test.toy": testEdit}, runs: 1},
		"a production file in the tree":        {disk: map[string]string{"calc/calc.toy": productionEdit}, runs: 2},
		"a production file in the run's files": {files: map[string]string{"calc/calc.toy": productionEdit}, runs: 2},
		"a production file of another package": {disk: map[string]string{"util/util.toy": utilEdit}, runs: 2},
		"a helper's file in the tree":          {helpers: []string{"util"}, disk: map[string]string{"util/util.toy": utilEdit}, runs: 2},
		"a helper's file in the run's files":   {helpers: []string{"util"}, files: map[string]string{"util/util.toy": utilEdit}, runs: 2},
	} {
		t.Run(name, func(t *testing.T) {
			root := checkingRoot(t)
			listed := filepath.Join(t.TempDir(), "listed")
			var runs []lang.PassOneRun
			judged, _ := toy.Toy{}.WithTestPackages(c.helpers).(toy.Toy)
			l := checking{ided: ided{fingerprinted{judged}}, runs: &runs, list: "echo listed >> '" + listed + `'; printf 'killed calc/calc.toy 2 \tx=$1\n' > report`}
			cfg := checkingConfig(t, l, root)
			check := func(files map[string]string) {
				t.Helper()
				cfg.Outcomes = &runner.OutcomeCache{Lang: l, Root: root} // each check reads the tree again
				s := BoundSelection(testruntest.MapOf(testlessCov()), l, cfg, root, files, SelectionFacts{})
				targets := map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}
				left, problem := PassOneBy(runwire.Broker, git.Adapter{}, targets, l, s, cfg, root, files, func(lang.Mutant) bool {
					return true
				})
				if problem != "" || len(left) != 1 {
					t.Fatalf("survivors %v, problem %q; want one survivor", left, problem)
				}
			}

			check(map[string]string{})
			for f, src := range c.disk {
				fixture.WriteFile(t, filepath.Join(root, f), src)
			}
			check(c.files)

			b, err := os.ReadFile(listed)
			if err != nil {
				t.Fatal(err)
			}
			if listings := strings.Count(string(b), "listed\n"); listings != c.runs || len(runs) != c.runs {
				t.Errorf("%d listings and %d runs of the helper, want %d of each", listings, len(runs), c.runs)
			}
		})
	}
}
