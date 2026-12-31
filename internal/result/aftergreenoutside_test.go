package result

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// failsOutside is toyCanned with a run that is red with a cause: it printed
// an outside record, a failure no unit carries.
type failsOutside struct{ toyCanned }

func (k failsOutside) Parse(stdout []byte) (lang.Result, string) {
	if strings.HasPrefix(string(stdout), "outside\n") {
		return lang.Red, "outside-tests"
	}
	return k.toyCanned.Parse(stdout)
}

// Dirty tests red with a cause end the run (#1890): no unit carries that
// failure, so the result has no units. With those of the affected units'
// run, a removal that broke a test that ran a deleted line would be allowed
// beside the failure no unit names.
func TestAfterGreenDirtyRedOutsideTests(t *testing.T) {
	root, log := toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	l := failsOutside{toyCanned{dirty: "outside\npass test_dirty\n", all: toyGreen, cov: toyRed, units: toyRed, log: log}}
	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"calc.toy": toySub})

	if problem != "" || s.Result != lang.Red || s.Cause != "outside-tests" || len(s.Units) != 0 {
		t.Errorf("got %v %q, units %v, problem %q; want red outside-tests with no units", s.Result, s.Cause, s.Units, problem)
	}
	if got, want := testRuns(t, log), []string{"dirty"}; !slices.Equal(got, want) {
		t.Errorf("runs %v, want %v", got, want)
	}
}
