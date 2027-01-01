package refactor

import (
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// elsewhereRunFails is fingerprinted whose coverage map run fails.
type elsewhereRunFails struct{ fingerprinted }

func (elsewhereRunFails) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

// With no map of the check's environment (#1833), a last green that cannot
// be mapped there is the run's problem: the deny says why there is no map,
// and the way out (Q135).
func TestChangedTestsSinceNamesTheFailedRunWithNoMap(t *testing.T) {
	root := helperElsewhere(t)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, elsewhereRunFails{}, headConfig(), root, "calc.toy", sinceCalc))

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "coverage map") || !strings.Contains(got.Reason, ": put helper_test.toy back to the last green's content") {
		t.Errorf("got %+v, want todd-error naming the coverage map run and the way out", got)
	}
}
