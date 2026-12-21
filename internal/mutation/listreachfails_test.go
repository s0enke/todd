package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// failingReachLister is reachLister whose listing fails.
type failingReachLister struct{ reachLister }

func (failingReachLister) DepsCommand() []string { return []string{"sh", "-c", "exit 3"} }

// A listing that fails gives no reach (#1390): unknown, never the reach
// read from its empty output.
func TestListReachOfAFailedListingIsNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}

	if reach := ListReachBy(git.Adapter{}, failingReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."}); reach != nil {
		t.Errorf("reach %v, want none", reach)
	}
}
