package covcache

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// readMap is a map whose units say what they read (#1528), but old's.
func readMap() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{Files: map[string]string{
			"go.mod": "h", "p/p.s": "h", "old/old.s": "h", "p/testdata/a": "h", "p/testdata/b": "h", "p/testdata/unread": "h", "p/testdata/link": "h",
			"q/q.s": "h", "old/testdata/o": "h", "old/testdata/far": "h", "p/testdata/x_test.go": "h", "p/assets/x": "h",
		}, Tests: map[string]covermap.TestFile{"p/testdata/x_test.go": {NonTests: "n1"}}},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m": ".", "m/p": "p", "m/q": "q", "m/old": "old"},
			Unseen:   []string{"p/assets/x"},
			Units: []lang.Unit{
				{Package: "m/p", Test: "TestA", Read: &lang.Reads{Files: []string{"p/testdata/a", "p/testdata/x_test.go"}}},
				{Package: "m/p", Test: "TestAssets", Read: &lang.Reads{Dirs: []string{"p/assets"}}},
				{Package: "m/p", Test: "TestAsks", Read: &lang.Reads{Files: []string{"p/testdata/new/n"}, Stats: []string{"p/testdata/more"}}},
				{Package: "m/p", Test: "TestLinked", Read: &lang.Reads{Files: []string{"p/testdata/link/in"}}},
				{Package: "m/p", Test: "TestLists", Read: &lang.Reads{Dirs: []string{"p/testdata"}}},
				{Package: "m/p", Test: "TestStats", Read: &lang.Reads{Stats: []string{"p/testdata/b"}}},
				{Package: "m/q", Test: "TestAll", Read: &lang.Reads{All: true}},
				{Package: "m/q", Test: "TestFar", Read: &lang.Reads{Files: []string{"p/testdata/a", "old/testdata/far", "q/q.s"}}},
				{Package: "m/q", Test: "TestNone", Read: &lang.Reads{}},
				{Package: "m/old", Test: "TestOld"},
			},
		},
	}
}

// A changed data file reruns its readers, in any package (#1528). One no
// unit read, one in a package's own dir (its build may read it) and one of
// a package whose units don't say what they read rerun that package whole
// too; a unit that reads everything reruns for each.
func TestStaleReads(t *testing.T) {
	set := func(p, h string) func(*covermap.Tree) { return func(n *covermap.Tree) { n.Files[p] = h } }
	gone := func(p string) func(*covermap.Tree) { return func(n *covermap.Tree) { delete(n.Files, p) } }
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		want   []string
		reads  int
	}{
		{"content, across packages", set("p/testdata/a", "h2"), []string{"m/p:TestA", "m/q:TestAll", "m/q:TestFar"}, 3},
		{"content of a file asked for by stat", set("p/testdata/b", "h2"), []string{"m/p:TestStats", "m/q:TestAll"}, 2},
		{"a link on the way", set("p/testdata/link", "h2"), []string{"m/p:TestLinked", "m/q:TestAll"}, 2},
		{"gone", gone("p/testdata/a"), []string{"m/p:TestA", "m/p:TestLists", "m/q:TestAll", "m/q:TestFar"}, 4},
		{"new, in a listed dir", set("p/testdata/c", "h"), []string{"m/p:TestLists", "m/q:TestAll"}, 2},
		{"new, asked for before", set("p/testdata/new/n", "h"), []string{"m/p:TestAsks", "m/p:TestLists", "m/q:TestAll"}, 3},
		{"new, in a new dir asked for before", set("p/testdata/more/sub/n", "h"), []string{"m/p:TestAsks", "m/p:TestLists", "m/q:TestAll"}, 3},
		{"no unit read it", set("p/testdata/unread", "h2"), []string{"m/p:", "m/q:TestAll"}, 1},
		{"in a package's dir", set("q/q.s", "h2"), []string{"m/q:"}, 0},
		{"new in a package's dir", set("p/new.s", "h"), []string{"m/p:", "m/q:TestAll"}, 1},
		{"new beside an unseen file, of no package that embeds", set("p/assets/y", "h"), []string{"m/p:TestAssets", "m/q:TestAll"}, 2},
		{"an unseen file gone, of no package that embeds", gone("p/assets/x"), []string{"m/p:TestAssets", "m/q:TestAll"}, 2},
		{"of a package that does not say", set("old/testdata/far", "h2"), []string{"m/old:", "m/q:TestAll", "m/q:TestFar"}, 2},
		{"a test file", func(n *covermap.Tree) {
			n.Files["p/testdata/x_test.go"] = "h2"
			n.Tests["p/testdata/x_test.go"] = covermap.TestFile{NonTests: "n2"}
		}, []string{"m/p:"}, 0},
		{"a new test file in a listed dir", func(n *covermap.Tree) {
			n.Files["p/testdata/y_test.go"] = "h"
			n.Tests["p/testdata/y_test.go"] = covermap.TestFile{NonTests: "n1"}
		}, []string{"m/p:"}, 0},
		{"new production code in a listed dir: a package of its own", func(n *covermap.Tree) {
			n.Files["p/testdata/a.go"] = "h"
			n.Shapes = map[string]lang.Shape{"p/testdata/a.go": {}}
		}, []string{"m/p/testdata:"}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := readMap().Tree
			c.change(&now)

			stale, by, all := staleness.StaleWith(readMap(), now, "", nil, nil)

			got := map[string]bool{}
			for _, u := range stale {
				got[u.Package+":"+u.Test] = true
			}
			if names := slices.Sorted(maps.Keys(got)); all || !slices.Equal(names, c.want) || by["by_read"] != c.reads {
				t.Errorf("stale %v by %v, all %v; want %v, %d by_read", names, by, all, c.want, c.reads)
			}
		})
	}
}

// An embedded file is its readers' too: a test may open the file itself.
func TestStaleReadsOfAnUnseenFile(t *testing.T) {
	was := readMap()
	was.Map.Unseen = []string{"p/testdata/a"}
	now := readMap().Tree
	now.Files["p/testdata/a"] = "h2"

	stale, by, all := staleness.StaleWith(was, now, t.TempDir(), nil, nil)

	if all || len(stale) != 3 || by["by_read"] != 3 {
		t.Errorf("stale %v by %v, all %v; want the 3 units that read it", stale, by, all)
	}
}
