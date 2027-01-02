package testruntest

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/testrun"
)

// The adapter in memory passes each row of the contract with the tree of the
// row in its answer (#2389).
func TestMapsContract(t *testing.T) {
	for _, r := range MapsRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(&Maps{A: testrun.MapA{Tree: r.Tree()}}, "/root"); err != nil {
				t.Error(err)
			}
		})
	}
}

// The rows refuse an answer with a problem, one without a tree, and one that
// names the tree on disk without the files set over it (#2389).
func TestMapsRowsRefuse(t *testing.T) {
	for _, r := range MapsRows {
		for name, a := range map[string]testrun.MapA{
			"a problem":        {Tree: r.Tree(), Problem: "no map"},
			"no tree":          {},
			"the tree on disk": {Tree: covermap.Tree{Files: MapsRow{Disk: r.Disk}.Tree().Files}},
		} {
			if r.Check(&Maps{A: a}, "/root") == nil {
				t.Errorf("the row %q takes an answer with %s", r.Name, name)
			}
		}
	}
}

// A row asks for the tree of root with its files set over it.
func TestMapsRowsAskForTheirTree(t *testing.T) {
	for _, r := range MapsRows {
		m := &Maps{A: testrun.MapA{Tree: r.Tree()}}

		_ = r.Check(m, "/root")

		if len(m.Asked) != 1 || m.Asked[0].Root != "/root" || len(m.Asked[0].Files) != len(r.Files) {
			t.Errorf("the row %q asked %+v, want one question about /root with %v", r.Name, m.Asked, r.Files)
		}
	}
}
