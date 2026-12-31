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

// A red tree's coverage run killed at the test timeout is amber/timeout
// (#990), as on green: no plain run after it, which would only time out
// again.
func TestRedEditCoverageRunTimesOut(t *testing.T) {
	root, log := toyProject(t)
	if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toyCanned{dirty: toyNone, all: toyGreen, cov: toyCovMap, log: log}, config(), root, nil); problem != "" || s.Result != lang.Green {
		t.Fatalf("before: %v %q", s.Result, problem)
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	mapping := new(bool)
	conf := config()
	conf.After = func(d time.Duration) <-chan time.Time {
		if !*mapping {
			return time.After(d)
		}
		fired := make(chan time.Time)
		close(fired)
		return fired
	}

	s, problem := State(runwire.Kept, git.Adapter{}, toyMapTimesOut{toyCanned{dirty: toyNone, all: toyGreen, units: toyRed, log: log}, mapping}, conf, root, map[string]string{"calc.toy": toySub}, true)

	if got := runs(t, log); problem != "" || s.Result != lang.Amber || s.Cause != "timeout" || !slices.Equal(got, []string{"dirty", "deps"}) {
		t.Errorf("got %v %q %q, runs %v; want amber timeout, runs [dirty deps]", s.Result, s.Cause, problem, got)
	}
}
