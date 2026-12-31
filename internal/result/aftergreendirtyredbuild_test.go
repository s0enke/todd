package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// After red dirty tests, a later run that does not build keeps the dirty
// run's red (#1890): as amber the edit would be allowed (#643). The result
// has no units, as a red with some units unknown would allow a removal.
func TestAfterGreenDirtyRedThenNoBuild(t *testing.T) {
	for name, c := range map[string]struct {
		cov, all, units string
		runs            []string
	}{
		"the affected units do not build":               {cov: toyNoMap, all: toyGreen, units: toyBroken, runs: []string{"dirty", "map", "units"}},
		"no affected unit is left, no test then builds": {cov: "pass test_add other\n", all: toyBroken, runs: []string{"dirty", "map", "all"}},
	} {
		t.Run(name, func(t *testing.T) {
			root, log := toyProject(t)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %v %q", s.Result, problem)
			}
			if err := os.Remove(log); err != nil {
				t.Fatal(err)
			}

			l := toyCanned{dirty: toyRed, all: c.all, cov: c.cov, units: c.units, log: log}
			s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

			if problem != "" || s.Result != lang.Red || s.Cause != "" || len(s.Units) != 0 {
				t.Errorf("got %v %q, units %v, problem %q; want red with no cause and no units", s.Result, s.Cause, s.Units, problem)
			}
			if got := testRuns(t, log); !slices.Equal(got, c.runs) {
				t.Errorf("runs %v, want %v", got, c.runs)
			}
		})
	}
}
