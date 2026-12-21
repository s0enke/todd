package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Integration, with the map store in files: a second adapter on the same
// root finds the first one's map and asks its inner adapter nothing.
func TestMapsKeepsItsMapsInFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	q := testrun.MapQ{Tree: testrun.Tree{Root: t.TempDir()}}
	over := func(inner *testruntest.Maps) Maps {
		return Maps{
			Inner: inner,
			Kept:  Files{},
			Scan:  func(testrun.Tree) (Scanned, string) { return Scanned{Now: calc}, "" },
			Log:   func(string, ...any) {},
		}
	}
	first := &testruntest.Maps{A: testrun.MapA{Map: both, Ran: both.Units}}
	if a := over(first).Map(q); a.Problem != "" || len(first.Asked) != 1 {
		t.Fatalf("problem = %q, asked = %v", a.Problem, first.Asked)
	}
	second := &testruntest.Maps{}
	if a := over(second).Map(q); len(a.Map.Units) != 2 || len(second.Asked) != 0 {
		t.Errorf("answer = %+v, asked = %v, want the kept map and no question", a, second.Asked)
	}
}
