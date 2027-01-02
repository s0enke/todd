package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A map behind in a helper file alone, whose tests all have their recorded
// shape, is mapped again by ChangedTestsSince itself, so its metrics line
// has the cost (#1197, roborev 4096).
func TestTheMetricsLineHasTheMapRunForAHelperTheMapIsBehindIn(t *testing.T) {
	root := helperBehind(t)
	c := headConfig()
	heard := hear(&c)

	ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc)

	judged := eventsOf[domainevent.ChangedTestsSinceJudged](heard)
	if !slices.ContainsFunc(judged, func(j domainevent.ChangedTestsSinceJudged) bool { return j.LastGreenMapped }) {
		t.Errorf("judgings of changed tests %+v; want one with the last green mapped", judged)
	}
}
