package result

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun"
)

// keptByAnother is a store whose latest map another check saved. Its map of
// each tree has edges and orders.
type keptByAnother struct{ testrun.KeptMaps }

func (keptByAnother) Latest(string) (covermap.Taken, bool) {
	return covermap.Taken{Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_another"}}}}, true
}

func (keptByAnother) Of(_ string, now covermap.Tree) (covermap.Taken, bool) {
	return covermap.Taken{Tree: now, Edges: map[string]string{"p": "hash"}, Orders: map[string][]string{"p": {"a", "b"}}}, true
}

// The map of HEAD is the one that its run answered, with the edges and the
// orders kept for its tree, also when another check saves a map in between
// (#2080).
func TestHeadMapIsTheMapOfItsRun(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
	root, log := toyProject(t)

	if _, timedOut := HeadMap(keptByAnother{runwire.Kept}, git.Adapter{}, toyCanned{cov: toyCovMap, log: log}, config(), root); timedOut {
		t.Fatal("the run timed out")
	}

	head, ok := runwire.Kept.Head(root)
	if !ok || len(head.Map.Units) != 1 || head.Map.Units[0].Test != "test_add" || head.Tree.Files["calc.toy"] == "" {
		t.Errorf("the map of HEAD %+v (%v), want test_add's of the tree with calc.toy", head, ok)
	}
	if !maps.Equal(head.Edges, map[string]string{"p": "hash"}) || !slices.Equal(head.Orders["p"], []string{"a", "b"}) {
		t.Errorf("edges %v and orders %v, want the kept ones", head.Edges, head.Orders)
	}
}
