package start

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// binds is scripted whose adapter finds now as the bindings of each tree.
type binds struct {
	scripted
	now lang.Bindings
}

func (binds) BindingsCommand() *lang.Analysis { return &lang.Analysis{Argv: []string{"true"}} }

func (b binds) ParseBindings([]byte) (lang.Bindings, error) { return b.now, nil }

// The map beside the record of a start has the bindings of the tree that its
// run read (#2231): without them it counts as a map from before the bindings.
func TestBeforeSavesTheBindingsOfItsOwnRun(t *testing.T) {
	c := ownCache(t)
	root, repo := vcstest.Committed(t, calc(add))
	want := lang.Bindings{"calc.toy": {"add": {{Name: "x.F", Path: "m/good"}}}}

	_, started, problem := Before(repo, binds{scripted{script: "echo ran calc.toy 2; echo pass test_add"}, want}, c, root)

	got, _ := covcache.Read[covermap.Taken](root, "last-green-map.json")
	if !started || problem != "" || !reflect.DeepEqual(got.Tree.Bindings, want) {
		t.Errorf("started %v, problem %q, bindings %v; want a start with %v", started, problem, got.Tree.Bindings, want)
	}
}
