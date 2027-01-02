package runwire

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// storedEcho is echoUnits with a fingerprint, which lets a check store its
// runs.
type storedEcho struct{ echoUnits }

func (storedEcho) Fingerprint() []string { return []string{"echo", "stored"} }

// A coverage run takes the stored passes of its tree like a units run
// (#1476): asked again in the next check for a test with a fresh map entry,
// it runs nothing and gives the test's result. The store of a check of
// another root answers nothing (#1295).
func TestCoverageRunTakesStoredResults(t *testing.T) {
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n",
	}
	for _, tc := range []struct {
		name    string
		another bool // the check's root is another
		asked   int  // runs of the second coverage run
		hit     bool
	}{
		{"the check's root", false, 0, true},
		{"another root", true, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // the user cache dir on macOS
			root := fixture.Committed(t, files)
			checked := root
			if tc.another {
				checked = fixture.Committed(t, files)
			}
			var asked [][]string
			l, c := storedEcho{echoUnits{asked: &asked}}, runner.LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: checked}
			if _, _, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, nil, true); problem != "" {
				t.Fatal(problem)
			}
			asked = nil
			c.Outcomes = &runner.OutcomeCache{Lang: l, Root: checked} // the next check
			var heard domaineventtest.Memory
			c.Events = &heard

			m, ran, _, problem := coverageRun(git.Adapter{}, l, c, root, nil, []lang.Unit{{Package: ".", Test: "test_sub"}}, false)

			hit := slices.ContainsFunc(eventsOf[domainevent.StoreHits](&heard), func(e domainevent.StoreHits) bool { return e.Store == "tests" })
			if problem != "" || len(asked) != tc.asked || hit != tc.hit || len(m.Units) != 2 || len(ran) != 1 || ran[0].Test != "test_sub" || ran[0].Failed {
				t.Errorf("asked %q, store hit %v, map %v, ran %v, problem %q; want %d runs, a hit %v, test_sub passed", asked, hit, m.Units, ran, problem, tc.asked, tc.hit)
			}
		})
	}
}
