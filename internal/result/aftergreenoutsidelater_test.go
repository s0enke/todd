package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// After red dirty tests, the affected units' run can be red with a cause
// too (#1890): no unit carries that failure, so the result has no units, as
// when the dirty run says it (TestAfterGreenDirtyRedOutsideTests).
func TestAfterGreenDirtyRedThenOutsideTests(t *testing.T) {
	root, log := toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	l := failsOutside{toyCanned{dirty: toyRed, all: toyGreen, cov: toyRed, units: "outside\n" + toyRed, log: log}}
	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	if problem != "" || s.Result != lang.Red || s.Cause != "outside-tests" || len(s.Units) != 0 {
		t.Errorf("got %v %q, units %v, problem %q; want red outside-tests with no units", s.Result, s.Cause, s.Units, problem)
	}
	if got, want := testRuns(t, log), []string{"dirty", "map", "units"}; !slices.Equal(got, want) {
		t.Errorf("runs %v, want %v", got, want)
	}
}
