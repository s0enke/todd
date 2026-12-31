package base

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
)

// keptNoNearest is a store that cannot take the lock of its maps, as a move
// of the record sees it (#2080).
type keptNoNearest struct{ testrun.KeptMaps }

func (keptNoNearest) Nearest(string, covermap.Tree) (covermap.Taken, bool) {
	return covermap.Taken{}, false
}

// A record that moves without a kept map leaves no map of an older tree
// beside it: its test packages would decide a verdict (Q104). With none, the
// next check builds one (EnsureMap, #2080).
func TestRecordedWithoutTheLockLeavesNoOlderMap(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	if err := runner.Kept.SaveLastGreen(root, covermap.Taken{TestPackages: []string{"older"}}); err != nil {
		t.Fatal(err)
	}
	was := runner.Kept
	t.Cleanup(func() { runner.Kept = was })
	runner.Kept = keptNoNearest{was}

	Recorded(repo, toy.Toy{}, runner.LoadConfig(), root, "calc.toy", add+mul, judge.Allowed("red", judge.State{Result: lang.Green}))

	if r, _ := Load(root); r.Files["calc.toy"] != covermap.FileHash([]byte(add+mul)) {
		t.Fatalf("the record did not move: %v", r)
	}
	if m, ok := runner.Kept.LastGreen(root); ok {
		t.Errorf("the map %+v is beside the new record, want none", m)
	}
}

// keptEdges is a store whose map of each tree has edges and orders.
type keptEdges struct{ testrun.KeptMaps }

func (keptEdges) Of(_ string, now covermap.Tree) (covermap.Taken, bool) {
	return covermap.Taken{Tree: now, Edges: map[string]string{"p": "hash"}, Orders: map[string][]string{"p": {"a", "b"}}}, true
}

// The map of the last green has the edges and the orders that the run kept
// with its map (#2233, #2080).
func TestLastGreenMappedHasTheEdgesOfItsRun(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	was := runner.Kept
	t.Cleanup(func() { runner.Kept = was })
	runner.Kept = keptEdges{was}

	if problem := LastGreenMapped(repo, toy.Toy{}, runner.LoadConfig(), root); problem != "" {
		t.Fatal(problem)
	}

	m, _ := runner.Kept.LastGreen(root)
	if !maps.Equal(m.Edges, map[string]string{"p": "hash"}) || !slices.Equal(m.Orders["p"], []string{"a", "b"}) {
		t.Errorf("edges %v and orders %v, want the kept ones", m.Edges, m.Orders)
	}
}
