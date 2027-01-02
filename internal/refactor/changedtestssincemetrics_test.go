package refactor

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// A production edit with a test file changed since the last green logs one
// "changed tests since" line (#1579, tech lead's review of #1588): the test
// files it judged, whether it mapped the last green first and how long that
// took, how long the whole step took, and its cause.
func TestChangedTestsSinceMetricsLine(t *testing.T) {
	for name, tc := range map[string]struct {
		root   func(*testing.T) string
		mapped bool
	}{
		"map in step": {sinceRoot, false},
		"map behind":  {behindRoot, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := tc.root(t)
			fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
			c := headConfig()
			heard := hear(&c)

			ChangedTestsSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc)

			got := eventsOf[domainevent.ChangedTestsSinceJudged](heard)
			if len(got) != 1 || got[0].Tests != 1 || got[0].LastGreenMapped != tc.mapped || got[0].Took <= 0 || got[0].Cause != "refactor" {
				t.Fatalf("judgings of changed tests %+v; want one: 1 test file, last green mapped %v, its time, cause refactor", got, tc.mapped)
			}
			// The map run spawns the toy's tests: never under a millisecond.
			if (got[0].MapMs > 0) != tc.mapped {
				t.Errorf("map run of %d ms; want above 0 only with the last green mapped (%v)", got[0].MapMs, tc.mapped)
			}
		})
	}
}
