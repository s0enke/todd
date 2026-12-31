package result

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// loadFails is toy whose command for the bindings fails: a load is a problem.
type loadFails struct{ toy.Toy }

func (loadFails) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Argv: []string{"false"}}
}

func (loadFails) ParseBindings([]byte) (lang.Bindings, error) { return nil, nil }

// The tree of a test edit takes its bindings from the kept map of the same
// tree, without a load (#2234).
func TestMapTreeTakesTheBindingsOfTheKeptMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	root, tree := t.TempDir(), t.TempDir()
	fixture.WriteFile(t, filepath.Join(tree, "calc.toy"), toyCalc)
	l := loadFails{}
	kept, err := staleness.Scan(git.Adapter{}, tree, l)
	if err != nil {
		t.Fatal(err)
	}
	kept.Environment = runner.MapEnvironment(l, config(), root)
	kept.Bindings = lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: "good"}}}}
	if err := runwire.Kept.Save(root, covermap.Taken{Tree: kept}); err != nil {
		t.Fatal(err)
	}

	now, unbound, err := mapTree(runwire.Kept, git.Adapter{}, l, config(), root, tree)

	if unbound != "" || err != nil || !reflect.DeepEqual(now.Bindings, kept.Bindings) {
		t.Errorf("bindings %v, problem %q, error %v; want %v", now.Bindings, unbound, err, kept.Bindings)
	}
}
