package runwire

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage map run killed at its limit is a problem, also when what it
// printed parses (#615): the map is all or nothing.
func TestCoverageMapTimedOutIsProblem(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	c := runner.LoadConfig()
	c.After = toytest.FireNow // the limit fires at once (#1081)

	_, timedOut, problem := CoverageMap(git.Adapter{}, toytest.EmptyOnTimeout{}, c, root, nil)

	if !timedOut || problem == "" {
		t.Errorf("timed out %v, problem %q; want a timeout and a problem", timedOut, problem)
	}
}
