package refactor

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// sameIDs is toyScripted that gives each test its name as its id, so an
// edit that keeps the names of the tests keeps their ids.
type sameIDs struct{ toyScripted }

func (sameIDs) TestIDs(pkg, _ []lang.Shape) map[string]string {
	ids := map[string]string{}
	for _, s := range pkg {
		for name := range s.Funcs {
			ids[name] = name
		}
	}
	return ids
}

// A test edit in a package with production code takes pass one from the
// detection map (#2132, Q94): a second check with the same production code
// and the same test ids runs no mutant of the function that the first one
// answered. A changed production line gives a miss. Each check still denies
// the edit that loses a detection, with the same text.
func TestOfTestEditBesideProductionTakesPassOneFromTheMap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		calc  string // calc.toy at the second check
		lines []string
		again bool // the second check runs the mutants of add
	}{
		{"the same production code", toyCalc, []string{"store miss tree", "store hit tree"}, false},
		{"a changed production line", strings.Replace(toyCalc, "$1 - $2", "$1 - $2 - 0", 1), []string{"store miss tree", "store miss tree"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
			k := sameIDs{toyScripted{named: toyGreen, all: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), catch: toyAddLine, log: filepath.Join(t.TempDir(), "runs")}}
			c := headConfig()
			c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
			check := func(comment string) (judge.Verdict, bool) {
				before := len(runs(t, k.log))
				c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
				v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, c, root, "calc_test.toy", strings.Replace(toyTests, "= 5 ]", "= 5 ] "+comment, 1), judge.State{Result: lang.Green}, nil)
				return v, slices.Contains(runs(t, k.log)[before:], "tests-mutation-after+add")
			}

			first, ran := check("# should be 5")
			if first.Verdict != "deny" || first.Cause != "test-weakened" || !ran {
				t.Fatalf("first check: got %s %q (%s), mutants of add ran: %v; want deny test-weakened after their run", first.Verdict, first.Cause, first.Reason, ran)
			}
			fixture.WriteFile(t, filepath.Join(root, "calc.toy"), tc.calc)

			second, ran := check("# should be five")

			if second.Verdict != first.Verdict || second.Cause != first.Cause || second.Reason != first.Reason {
				t.Errorf("second check: got %s %q (%s), want the first one's %s %q (%s)", second.Verdict, second.Cause, second.Reason, first.Verdict, first.Cause, first.Reason)
			}
			if ran != tc.again {
				t.Errorf("second check: mutants of add ran: %v, want %v", ran, tc.again)
			}
			if lines := passOneLines(t, c.Metrics); !slices.Equal(lines, tc.lines) {
				t.Errorf("lines %q, want %q", lines, tc.lines)
			}
		})
	}
}
