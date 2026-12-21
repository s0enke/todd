package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// slowReachLister is reachLister whose listing outlasts its limit.
type slowReachLister struct{ reachLister }

func (slowReachLister) DepsCommand() []string { return []string{"sleep", "30"} }

// A listing stopped at its limit gives no reach (#1390): unknown, never
// the reach read from the output it never printed.
func TestListReachOfATimedOutListingIsNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}
	c.After = func(time.Duration) <-chan time.Time { // the limit fires at once
		ch := make(chan time.Time)
		close(ch)
		return ch
	}

	if reach := ListReachBy(git.Adapter{}, slowReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."}); reach != nil {
		t.Errorf("reach %v, want none", reach)
	}
}
