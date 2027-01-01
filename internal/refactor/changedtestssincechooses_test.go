package refactor

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// sinceTwiceStrengthened is sinceStrengthened with test_sub asking once more.
const sinceTwiceStrengthened = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] && [ \"$(sub 5 2)\" = 3 ] && [ \"$(sub 7 2)\" = 5 ]\n}\n"

// The "changed tests since" step's pass one runs each mutant against the
// tests that ran its function in the map of the tree with the edit, as
// the gate does (#1604): sub's mutants meet test_sub, not each test of the
// package. Both routes into it, a production edit (#1579) and a test edit
// (Q117), choose so. The production edit adds mul, which no test reaches:
// the selection adds the tests an edited function reaches, as the gate's.
func TestChangedTestsSinceChoosesCoveringTests(t *testing.T) {
	for name, edit := range map[string]struct{ file, content string }{
		"production edit": {"calc.toy", sinceCalc + "mul() {\n\techo $(($1 * $2))\n}\n"},
		"test edit":       {"calc_test.toy", sinceTwiceStrengthened},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := sinceRoot(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
			var runs [][]string
			l := selectionRunSeen{runs: &runs}

			judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, l, headConfig(), root, edit.file, edit.content))

			if len(runs) == 0 || slices.ContainsFunc(runs, func(tests []string) bool { return !slices.Equal(tests, []string{"test_sub"}) }) {
				t.Errorf("mutation runs of %q, want each of test_sub alone", runs)
			}
		})
	}
}

// sinceUnmapped is toy whose coverage run's output todd cannot read: no
// map of the tree with the edit.
type sinceUnmapped struct{ toy.Toy }

func (sinceUnmapped) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.New("unreadable")
}

// With no map of the tree with the edit, the step's pass one runs every
// test of the package, as before #1604, and its selection line says why.
func TestChangedTestsSinceWithoutMapRunsWholePackage(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
	c := headConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, sinceUnmapped{}, c, root, "calc.toy", sinceCalc))

	b, _ := os.ReadFile(c.Metrics)
	var whole []string
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var rec map[string]any
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if w, ok := rec["whole"].(string); ok && rec["msg"] == "selection" {
			whole = append(whole, w)
		}
	}
	unnamed := func(w string) bool {
		return !strings.HasPrefix(w, "no map: ") || strings.Contains(w, "unchangedSince runs every test")
	}
	if len(whole) == 0 || slices.ContainsFunc(whole, unnamed) {
		t.Errorf("selection lines whole %q, want each the map run's problem after \"no map: \"", whole)
	}
}
