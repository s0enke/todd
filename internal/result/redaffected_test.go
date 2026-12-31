package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// Only a red tree's production edit (affected) runs its affected tests
// with coverage (#990): without affected they run plainly, with no
// coverage run.
func TestUnaffectedEditRunsPlain(t *testing.T) {
	root, log := redTree(t)

	s, problem := State(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyGreen, all: toyGreen, units: toyRed, cov: toyCovMap, log: log}, config(), root, map[string]string{"calc.toy": toySwap}, false)

	if got := runs(t, log); problem != "" || s.Result != lang.Red || !slices.Equal(got, []string{"dirty", "units"}) {
		t.Errorf("got %v %q, runs %v; want red, runs [dirty units]", s.Result, problem, got)
	}
}
