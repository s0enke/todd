package runwire

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The port as todd wires it passes each row of its contract (#2389).
func TestWiredMapsContract(t *testing.T) {
	for _, r := range testruntest.MapsRows {
		t.Run(r.Name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir())
			root := fixture.Committed(t, r.Disk)
			l := toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}

			if err := r.Check(Maps(Kept, git.Adapter{}, l, runner.LoadConfig()), root); err != nil {
				t.Error(err)
			}
		})
	}
}

// An answer about a copy that cannot be read names no tree: the scan did not
// end (#2389).
func TestMapInNamesNoTreeOfACopyItCannotRead(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	l, c := toytest.PassesAsked{Log: filepath.Join(t.TempDir(), "log")}, runner.LoadConfig()
	c.Env = []string{"A=1"} // so that the environment is not empty

	a, _ := mapIn(Kept, git.Adapter{}, l, c, filepath.Join(t.TempDir(), "none"), testrun.MapQ{Root: t.TempDir()})

	if a.Problem == "" || !reflect.DeepEqual(a.Tree, covermap.Tree{}) {
		t.Errorf("problem %q of the tree %+v, want a problem and no tree", a.Problem, a.Tree)
	}
}
