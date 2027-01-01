package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// The end of a removal is judged against the last green, not the tree before
// it (#1026): without a map of the last green, a todd-error that says so.
func TestRemovalStepWithoutLastGreenMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests})
	content := strings.Replace(toyTests, "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n", "", 1)

	got := judge.OfLost(LostSinceLastGreen(runwire.Broker, runwire.Kept, git.Adapter{}, toyScripted{}, headConfig(), root, "calc_test.toy", content, judge.State{Result: lang.Green, RemovalTests: true}))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "map of the last green") {
		t.Errorf("got %+v, want a todd-error about the last green's map", got)
	}
}
