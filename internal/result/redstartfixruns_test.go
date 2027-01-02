package result

import (
	"os"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// The fix of the failing test of a red start is one dirty run: that run has
// the result of the test, so no later run asks for it again (#1703).
func TestStateOfTheFixOfAFailureOfTheStartRunsItOnce(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	root, log := toyProject(t)
	c := config()
	c.T0 = true
	if problem := base.LastGreenMapped(runwire.Kept, git.Adapter{}, toyCanned{cov: toyRed, log: log}, c, root); problem != "" {
		t.Fatal(problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}

	s, problem := State(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyGreen, units: toyGreen, all: toyGreen, log: log}, c, root, map[string]string{"calc_test.toy": toyTest + "# more\n"}, false)

	if got := runs(t, log); problem != "" || s.Result != lang.Green || !slices.Equal(got, []string{"dirty"}) {
		t.Errorf("got %v %q with the runs %v, want green with the dirty run alone", s.Result, problem, got)
	}
}
