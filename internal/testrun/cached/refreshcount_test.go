package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// A stale unit that covers nothing of the map counts once in the numbers of
// the map refresh line (#1964): package r, which has no unit in the maps,
// runs whole, and two changed files ask for that. It held before #1964 too:
// new tests and whole packages come from sets.
func TestRefreshCountsAUnitOutsideTheMapOnce(t *testing.T) {
	tree := func(data string) covcache.Tree {
		c := calc(1, "sub", "add", "old")
		c.Files["r/one.txt"], c.Files["r/two.txt"] = data, data
		return c
	}
	before := covcache.Cache{Tree: tree("old"), Map: lang.CoverageMap{Units: wasMap.Units, Packages: map[string]string{"p": "p", "q": "q", "r": "r"}}}
	store := &mapList{kept: []covcache.Cache{before}, proven: []covcache.Cache{before}}
	run := &cannedRun{a: testrun.MapA{Map: before.Map}}
	m, lines := asking(tree("new"), run, store)

	m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

	if want := "map refresh [gate open picked kept kept 1 proven [1]]"; len(*lines) == 0 || (*lines)[0] != want {
		t.Errorf("logged %q, want %q first", *lines, want)
	}
	if len(run.asked) != 1 || run.asked[0] != "/root map[f:set] [r.]" {
		t.Errorf("ran %q, want package r whole, once", run.asked)
	}
}
