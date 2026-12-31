package runwire

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The broker's maps are those of the real chain for the language and the run
// config asked for, and the chain keeps its map in the broker's store (#1728).
func TestWiredBrokerGivesTheRealChainOverItsStore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo 1\n}\n"})
	kept := &testruntest.KeptMaps{}
	var broker runner.MapsBroker = runner.WiredBroker{Kept: kept}

	a := broker.For(git.Adapter{}, toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, runner.LoadConfig()).Map(testrun.MapQ{Root: root})

	if a.Problem != "" || !slices.Equal(toytest.NamesOf(a.Map.Units), []string{"test_all"}) {
		t.Errorf("got %+v, want the map of test_all", a)
	}
	if _, ok := kept.Latest(root); !ok {
		t.Error("no map in the store of the broker, want the one of the run")
	}
}
