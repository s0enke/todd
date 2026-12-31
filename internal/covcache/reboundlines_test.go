package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// Each line of a rebound const counts, not only its first or its last one,
// and the units come in the order of the files and of their lines, the same
// on each run (#2231).
func TestStaleReboundLinesInOrder(t *testing.T) {
	files := []string{"a/five.go", "a/four.go", "a/one.go", "a/three.go", "a/two.go"}
	tree := func(from string) covermap.Tree {
		n := covermap.Tree{Files: map[string]string{}, Shapes: map[string]lang.Shape{}, Decls: map[string][]lang.Decl{}, Bindings: lang.Bindings{}}
		for _, f := range files {
			n.Files[f] = "1"
			n.Shapes[f] = lang.Shape{Skeleton: f}
			n.Decls[f] = []lang.Decl{{Kind: "const", Source: "const (" + f + ")", Names: f, Lines: [2]int{5, 7}}}
			n.Bindings[f] = map[string][]lang.Binding{f: {{Name: "x.K", Path: from}}}
		}
		return n
	}
	kept := covermap.Cache{Tree: tree("m/good"), Map: lang.CoverageMap{Packages: map[string]string{"m/a": "a", "m/b": "b"}}}
	stands := map[lang.Line]lang.Stand{}
	var want []string
	for i, f := range files {
		for n := 5; n <= 7; n++ {
			at := 10*(i+1) + n
			name := "Test" + f + string(rune('0'+n))
			stands[lang.Line{File: f, Line: n}] = lang.Stand{Lines: []lang.Line{{File: "b/b.go", Line: at}}}
			kept.Map.Units = append(kept.Map.Units, lang.Unit{Package: "m/b", Test: name, Ran: []lang.Block{{File: "b/b.go", From: at, To: at}}})
			want = append(want, name)
		}
	}
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		at := map[lang.Line]lang.Stand{}
		for _, l := range lines {
			at[l] = stands[l]
		}
		return at, nil
	}

	for range 10 {
		stale, _, all := staleness.StaleWith(kept, tree("m/bad"), "", standing, nil)

		var got []string
		for _, u := range stale {
			got = append(got, u.Test)
		}
		if !slices.Equal(got, want) || all {
			t.Fatalf("got %v (all: %v), want %v", got, all, want)
		}
	}
}
