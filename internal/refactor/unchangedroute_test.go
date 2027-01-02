package refactor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// Before the cycle-end gate, check calls UnchangedSince without
// ChangedTestsSince: the runs of that judging name the route of changed tests
// too (#1463).
func TestUnchangedSinceLogsItsRouteItself(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := sinceRoot(t)
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), sinceStrengthened)
	c := headConfig()
	heard := hear(&c)

	UnchangedSince(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", sinceCalc)

	if got, want := routesOf[domainevent.PassOneRunPlanned](heard), []string{"changed-tests-since"}; !slices.Equal(got, want) {
		t.Errorf("the pass 1 runs have the routes %q, want %q", got, want)
	}
}
