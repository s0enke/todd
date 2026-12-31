package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// AfterGreen is green when a unit fails under coverage but passes plainly
// (#118): the coverage run reports the failure, but the result is the failed
// units re-run plainly, as coverageResult does. Here the coverage run reports
// a failing test; re-running it plainly passes, so the edit is green, and no
// full fallback run (#277) is needed.
func TestAfterGreenRerunsFailedUnitPlainly(t *testing.T) {
	root, log := toyProject(t)
	l := toyCanned{
		dirty: toyGreen,
		cov:   "pass test_add\nfail test_neg\n",
		units: "pass test_neg\n",
		log:   log,
	}

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	got := runs(t, log)
	if problem != "" || s.Result != lang.Green || !slices.Contains(got, "units") || slices.Contains(got, "all") {
		t.Errorf("got %v %q, runs %v; want green with the failed unit re-run plainly (units, no all)", s.Result, problem, got)
	}
}
