package result

import (
	"os"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// redTree is a calc project whose map of HEAD is built, and its run log.
func redTree(t *testing.T) (root, log string) {
	t.Helper()
	root, log = toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	return root, log
}

// A red tree's edit that its affected tests pass runs them once, with
// coverage, and no more (#990): each says it passed.
func TestRedEditGreenInOneRun(t *testing.T) {
	root, log := redTree(t)

	s, problem := State(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyRed, units: toyRed, cov: toyCovMap, log: log}, config(), root, map[string]string{"calc.toy": toySwap}, true)

	if got := testRuns(t, log); problem != "" || s.Result != lang.Green || !s.Units[lang.UnitID{".", "test_add"}] || !slices.Equal(got, []string{"dirty", "map"}) {
		t.Errorf("got %v %q, units %v, runs %v; want green, test_add passed, runs [dirty map]", s.Result, problem, s.Units, got)
	}
}

// coverageAsked is toyCanned that notes the units its coverage run is
// asked for.
type coverageAsked struct {
	toyCanned
	seen *[]lang.Unit
}

func (k coverageAsked) Units(d time.Duration, units []lang.Unit) *lang.Analysis {
	*k.seen = units
	return k.toyCanned.Units(d, units)
}

// The coverage run of a red tree's edit names the affected tests, not
// every test (#990).
func TestRedEditCoverageRunNamesTheAffected(t *testing.T) {
	root, log := redTree(t)
	var seen []lang.Unit

	_, _ = State(runwire.Kept, git.Adapter{}, coverageAsked{toyCanned{dirty: toyNone, all: toyRed, units: toyRed, cov: toyCovMap, log: log}, &seen}, config(), root, map[string]string{"calc.toy": toySwap}, true)

	if !slices.ContainsFunc(seen, func(u lang.Unit) bool { return u.Test == "test_add" }) {
		t.Errorf("the coverage run named %v, want test_add", seen)
	}
}

// A red tree's edit whose build fails keeps the plain run (#990, #222): a
// coverage run would fail on the build. The file that does not build
// leaves no affected tests to name, so every test runs.
func TestRedEditBuildFailureRunsPlain(t *testing.T) {
	root, log := redTree(t)

	s, problem := State(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyBroken, all: toyRed, units: toyRed, cov: toyCovMap, log: log}, config(), root, map[string]string{"calc.toy": toyBroke}, true)

	if got := runs(t, log); problem != "" || s.Result != lang.Amber || s.Cause != "compile-error" || !slices.Equal(got, []string{"dirty", "all"}) {
		t.Errorf("got %v %q %q, runs %v; want amber compile-error, runs [dirty all]", s.Result, s.Cause, problem, got)
	}
}
