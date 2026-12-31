package refactor

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// A missed mutant's run before the edit needs the package's tests from the
// coverage map (#960): a map todd can't build is a todd error with the
// map's own problem, not a lost mutant.
func TestOfMissedMutantWithoutAMap(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	k := toyScripted{named: toyGreen, profile: toyAddRan, after: toyReport("survived", toyAdd), mapFails: true, log: filepath.Join(t.TempDir(), "runs")}
	c := runner.LoadConfig()

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, k, c, root, "calc_test.toy", toyReworded, judge.State{Result: lang.Green}, nil)

	_, problem := testrun.UnitsMap(runwire.Broker.For(git.Adapter{}, k, c), root, nil)
	if got.Verdict != "deny" || got.Cause != "todd-error" || problem == "" || got.Reason != problem {
		t.Errorf("got %s %q (%s), want deny todd-error: %s", got.Verdict, got.Cause, got.Reason, problem)
	}
}
