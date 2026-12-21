package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/runport"
	"github.com/s0enke/todd/internal/runport/fake"
)

// Integration, with the map store in files: a second adapter on the same
// root finds the first one's map and asks its inner adapter nothing.
func TestMapsKeepsItsMapsInFiles(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	q := runport.MapQ{Tree: runport.Tree{Root: t.TempDir()}}
	over := func(inner *fake.Maps) covcache.Maps {
		return covcache.Maps{
			Inner: inner,
			Kept:  covcache.Files{},
			Scan:  func(runport.Tree) (covcache.Scanned, string) { return covcache.Scanned{Now: calc}, "" },
			Log:   func(string, ...any) {},
		}
	}
	first := &fake.Maps{A: runport.MapA{Map: both, Ran: both.Units}}
	if a := over(first).Map(q); a.Problem != "" || len(first.Asked) != 1 {
		t.Fatalf("problem = %q, asked = %v", a.Problem, first.Asked)
	}
	second := &fake.Maps{}
	if a := over(second).Map(q); len(a.Map.Units) != 2 || len(second.Asked) != 0 {
		t.Errorf("answer = %+v, asked = %v, want the kept map and no question", a, second.Asked)
	}
}
