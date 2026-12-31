package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// setMap is a map of two tests with data sets: TestCases lists its fixtures
// and each data set reads its own, TestOne has one data set (#1528).
func setMap() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files:  map[string]string{"p/p.go": "h", "p/p.s": "h", "p/testdata/a": "h", "p/testdata/b": "h", "p/one/x": "h", "q/q.s": "h", "q/testdata/z": "h", "r/r.s": "h"},
			Shapes: map[string]lang.Shape{"p/p.go": {Funcs: map[string]lang.Func{"F": {Body: "f1", From: 1, To: 3}}}},
		},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/p": "p", "m/q": "q", "m/r": "r"},
			Units: []lang.Unit{
				{Package: "m/r", Test: "TestMixed/a", Read: &lang.Reads{Files: []string{"q/testdata/z"}}},
				{Package: "m/r", Test: "TestMixed/b"},
				{Package: "m/p", Test: "TestCases/a", Ran: []lang.Block{{File: "p/p.go", From: 1, To: 3}}, Read: &lang.Reads{Files: []string{"p/testdata/a"}, Dirs: []string{"p/testdata"}}},
				{Package: "m/p", Test: "TestCases/b", Read: &lang.Reads{Files: []string{"p/testdata/b"}, Dirs: []string{"p/testdata"}}},
				{Package: "m/p", Test: "TestOne/x", Read: &lang.Reads{Files: []string{"p/one/x"}}},
				{Package: "m/q", Test: "TestZ", Read: &lang.Reads{Files: []string{"q/testdata/z"}}},
			},
		},
	}
}

// A file that each data set of a test read was read by the test's own code:
// it may name other data sets now, so the test reruns, once, in place of the
// data sets the map knows. A file that some of them read reruns those.
func TestStaleReadsOfDataSets(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		want   []string
		reads  int
	}{
		{"one data set's fixture", func(n *covermap.Tree) { n.Files["p/testdata/a"] = "h2" }, []string{"m/p:TestCases/a"}, 1},
		{"a new fixture", func(n *covermap.Tree) { n.Files["p/testdata/c"] = "h" }, []string{"m/p:TestCases"}, 1},
		{"a new fixture, and one data set's", func(n *covermap.Tree) { n.Files["p/testdata/a"], n.Files["p/testdata/c"] = "h2", "h" }, []string{"m/p:TestCases"}, 1},
		{"the other data set does not say what it read", func(n *covermap.Tree) { n.Files["q/testdata/z"] = "h2" }, []string{"m/q:TestZ", "m/r:TestMixed"}, 2},
		{"the fixture of the only data set", func(n *covermap.Tree) { n.Files["p/one/x"] = "h2" }, []string{"m/p:TestOne"}, 1},
		{"a new fixture, and code a data set ran", func(n *covermap.Tree) {
			n.Files["p/testdata/c"], n.Files["p/p.go"] = "h", "h2"
			n.Shapes["p/p.go"] = lang.Shape{Funcs: map[string]lang.Func{"F": {Body: "f2", From: 1, To: 3}}}
		}, []string{"m/p:TestCases"}, 1},
		{"a new fixture, and the package runs whole", func(n *covermap.Tree) { n.Files["p/testdata/c"], n.Files["p/p.s"] = "h", "h2" }, []string{"m/p:"}, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := setMap().Tree
			c.change(&now)

			stale, by, all := staleness.StaleWith(setMap(), now, "", nil, nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if slices.Sort(got); all || !slices.Equal(got, c.want) || by["by_read"] != c.reads {
				t.Errorf("stale %v by %v, all %v; want %v, %d by_read", got, by, all, c.want, c.reads)
			}
		})
	}
}
