package runwire

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/cached"
	"github.com/s0enke/todd/internal/runport/plain"
	"github.com/s0enke/todd/internal/staleness"
)

// A coverage map run killed at its limit is a problem, also when what it
// printed parses (#615): the map is all or nothing.
func TestCoverageMapTimedOutIsProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := runner.LoadConfig()
	c.Until = time.Now().Add(500 * time.Millisecond) // the check's deadline kills it, not the 10 s watchdog grace

	cp := &plain.Copies{VCS: git.Adapter{}, L: emptyOnTimeout{}}
	defer cp.Remove()
	a := plain.PlainMaps{L: emptyOnTimeout{}, C: c, Copies: cp}.Map(runport.MapQ{Tree: runport.Tree{Root: root}})
	timedOut, problem := a.TimedOut, a.Problem
	if !timedOut || problem == "" {
		t.Errorf("timed out %v, problem %q; want a timeout and a problem", timedOut, problem)
	}
}

// emptyOnTimeout is toy whose coverage map run sleeps past any limit and
// whose parse reads no output as an empty map, without an error.
type emptyOnTimeout struct{ toy.Toy }

func (emptyOnTimeout) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, nil
}

func (emptyOnTimeout) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sleep", "5"}}
}
