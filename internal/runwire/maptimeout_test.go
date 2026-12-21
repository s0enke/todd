package runwire

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/runport"
)

// A coverage map run killed at its limit is a problem, also when what it
// printed parses (#615): the map is all or nothing.
func TestCoverageMapTimedOutIsProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := runner.LoadConfig()
	c.Until = time.Now().Add(500 * time.Millisecond) // the check's deadline kills it, not the 10 s watchdog grace

	_, timedOut, problem := func() (m lang.CoverageMap, timedOut bool, problem string) {
	m, _, timedOut, problem = func() (m lang.CoverageMap, ran []lang.Unit, timedOut bool, problem string) {
	a := runport.Maps(wiredMaps{git.Adapter{}, emptyOnTimeout{}, c}).Map(runport.MapQ{Tree: runport.Tree{Root: root, Files: nil}, Also: nil, All: false})
	return a.Map, a.Ran, a.TimedOut, a.Problem
}()
	return m, timedOut, problem
}()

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
