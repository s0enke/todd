package refactor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A mutant the tests miss after a test edit, on a line the changed tests
// never ran per the coverage map of the tree before it, is no lost one
// (#499): the unchanged tests are the same before the edit, so it does not
// run again on the tree before it. One on a line they ran still does, alone
// (#960): the edit may have stopped running it.
func TestOfDropsMissedMutantsTheChangedTestsNeverRan(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cov    string
		before bool // the missed mutant's run before the edit
	}{
		// test_add ran add's first and last line, not its body, where toyAdd is.
		{"a line they never ran", "ran calc.toy 2\nran calc.toy 4\ntook 1000\npass test_add\n", false},
		{"a line they ran", toyCovMap, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
			k := toyScripted{named: toyGreen, profile: toyAddRan, cov: tc.cov, after: toyReport("survived", toyAdd),
				before: toyReport("killed"), log: filepath.Join(t.TempDir(), "runs")}

			v := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, runner.LoadConfig(), root, "calc_test.toy", toyReworded, judge.State{Result: lang.Green}, nil)

			got := runs(t, k.log)
			if ran := slices.Contains(got, "units+test_add+test_sub"); v.Cause != "refactor" || ran != tc.before {
				t.Errorf("verdict %+v, runs %v; want refactor, the missed mutant's run before the edit: %v", v, got, tc.before)
			}
		})
	}
}
