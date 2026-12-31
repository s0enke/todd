package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// embedMap is a map where package e may embed what lies in its folder, also
// below the nested package n; r reads the data there and beside it (#1528).
func embedMap(embedding ...string) covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"m.s": "h", "e/e.s": "h", "e/n/n.s": "h", "e/n/data/x": "h", "ex/ex.s": "h", "ex/data/x": "h", "r/r.s": "h"},
		},
		Map: lang.CoverageMap{
			Packages:  map[string]string{"m": ".", "m/e": "e", "m/e/n": "e/n", "m/ex": "ex", "m/r": "r"},
			Embedding: embedding,
			Units: []lang.Unit{
				{Package: "m", Test: "TestRoot", Read: &lang.Reads{}},
				{Package: "m/e", Test: "TestEmbeds", Read: &lang.Reads{}},
				{Package: "m/r", Test: "TestLists", Read: &lang.Reads{Dirs: []string{"e/n/data", "ex/data"}}},
				{Package: "m/r", Test: "TestReads", Read: &lang.Reads{Files: []string{"e/n/data/x"}}},
				{Package: "m/r", Test: "TestStats", Read: &lang.Reads{Stats: []string{"ex/data/x"}}},
			},
		},
	}
}

// A test file that goes is in no embeds: no embedding package runs for it.
func TestStaleEmbeddingWithoutATestFileGone(t *testing.T) {
	was, now := embedMap("m/e"), embedMap().Tree
	was.Tree.Files["e/n/data/y_test.go"] = "h"
	was.Tree.Tests = map[string]covermap.TestFile{"e/n/data/y_test.go": {NonTests: "n1"}}

	stale, _, all := staleness.StaleWith(was, now, "", nil, nil)

	if all || slices.ContainsFunc(stale, func(u lang.Unit) bool { return u.Package == "m/e" }) {
		t.Errorf("stale %v, all %v; want nothing of m/e", stale, all)
	}
}

// A data file that comes or goes under the folder of a package that embeds
// may be in its embeds now: that package and the file's own run whole.
func TestStaleEmbedding(t *testing.T) {
	for _, c := range []struct {
		name      string
		embedding []string
		change    func(*covermap.Tree)
		want      []string
	}{
		{"new", []string{"m/e"}, func(n *covermap.Tree) { n.Files["e/n/data/y"] = "h" }, []string{"m/e/n:", "m/e:", "m/r:TestLists"}},
		{"new, and the root embeds", []string{"m"}, func(n *covermap.Tree) { n.Files["e/n/data/y"] = "h" }, []string{"m/e/n:", "m/r:TestLists", "m:"}},
		{"gone", []string{"m/e"}, func(n *covermap.Tree) { delete(n.Files, "e/n/data/x") }, []string{"m/e/n:", "m/e:", "m/r:TestLists", "m/r:TestReads"}},
		{"content, no reader in its own package", []string{"m/e"}, func(n *covermap.Tree) { n.Files["e/n/data/x"] = "h2" }, []string{"m/e/n:", "m/r:TestReads"}},
		{"content, another package asks for it", []string{"m/e"}, func(n *covermap.Tree) { n.Files["ex/data/x"] = "h2" }, []string{"m/ex:", "m/r:TestStats"}},
		{"new, in no embedding folder", []string{"m/e"}, func(n *covermap.Tree) { n.Files["ex/data/y"] = "h" }, []string{"m/ex:", "m/r:TestLists"}},
		{"a new test file", []string{"m/e"}, func(n *covermap.Tree) {
			n.Files["e/n/data/y_test.go"] = "h"
			n.Tests = map[string]covermap.TestFile{"e/n/data/y_test.go": {NonTests: "n1"}}
		}, []string{"m/e/n:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := embedMap().Tree
			c.change(&now)

			stale, _, all := staleness.StaleWith(embedMap(c.embedding...), now, "", nil, nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if slices.Sort(got); all || !slices.Equal(got, c.want) {
				t.Errorf("stale %v, all %v; want %v", got, all, c.want)
			}
		})
	}
}
