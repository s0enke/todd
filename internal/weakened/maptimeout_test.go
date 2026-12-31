package weakened

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// hangingMap is toy whose coverage run hangs until its limit.
type hangingMap struct{ toy.Toy }

func (hangingMap) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "5"}}
}

// A coverage run of the tree before that is killed at its limit is the
// problem: the tests of that tree do not run again, which would only time
// out again.
func TestOfLostMapTimedOutRunsNothingAgain(t *testing.T) {
	root, _ := toyProject(t)
	c := config()
	limits := 0 // one for each run
	c.After = func(d time.Duration) <-chan time.Time {
		limits++
		if limits != 2 { // the package listing is the first run, the map's the second
			return time.After(d)
		}
		fired := make(chan time.Time)
		close(fired)
		return fired
	}

	_, _, _, problem := OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, hangingMap{}, c, root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if problem == "" || limits != 2 {
		t.Errorf("problem %q after %d runs; want the timeout after the listing and the map's run", problem, limits)
	}
}
