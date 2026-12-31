package result

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The wide coverage run of a production edit leaves a proven map of the
// edited tree, whether its tests pass or fail, on a green tree and on a red
// one (#1767). A test edit leaves none, nor does the run for the state
// before an edit.
func TestProductionEditSavesAProvenMap(t *testing.T) {
	failed := "ran calc.toy 1\nran calc.toy 2\nran calc.toy 3\nfail test_add\n"
	onRed := func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
		return State(runwire.Kept, git.Adapter{}, l, c, root, files, true)
	}
	onGreen := func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
		return AfterGreen(runwire.Kept, git.Adapter{}, l, c, root, files)
	}
	testEdit := func(l lang.Language, c runner.Config, root string, files map[string]string) (judge.State, string) {
		return State(runwire.Kept, git.Adapter{}, l, c, root, files, false)
	}
	for _, c := range []struct {
		name          string
		check         func(lang.Language, runner.Config, string, map[string]string) (judge.State, string)
		file, content string
		cov           string
		result        lang.Result
		saved         int
	}{
		{"on green, passes", onGreen, "calc.toy", toySwap, toyCovMap, lang.Green, 1},
		{"on green, fails", onGreen, "calc.toy", toySub, failed, lang.Red, 1},
		{"on red, passes", onRed, "calc.toy", toySwap, toyCovMap, lang.Green, 1},
		{"on red, fails", onRed, "calc.toy", toySub, failed, lang.Red, 1},
		{"a test edit", testEdit, "calc_test.toy", toyMore, toyCovMap, lang.Red, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := redTree(t)
			if got := runwire.Kept.Proven(root); len(got) != 0 {
				t.Fatalf("%d proven maps after the state before the edit, want none", len(got))
			}

			s, problem := c.check(toyCanned{dirty: toyNone, all: toyGreen, units: toyRed, cov: c.cov, log: log}, config(), root, map[string]string{c.file: c.content})

			if problem != "" || s.Result != c.result {
				t.Errorf("got %v %q, want %v", s.Result, problem, c.result)
			}
			proven := runwire.Kept.Proven(root)
			if len(proven) != c.saved {
				t.Fatalf("%d proven maps, want %d", len(proven), c.saved)
			}
			for _, p := range proven {
				if p.Tree.Files[c.file] != covermap.FileHash([]byte(c.content)) {
					t.Errorf("the proven map is of another %s, want the edited one", c.file)
				}
			}
		})
	}
}
