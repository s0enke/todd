package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// An unseen file (an embedded helper's source) whose function bodies alone
// changed re-runs the units standing for those functions' lines, not for
// every line of the file (#1303). A change outside the bodies, a gone
// function or a file without a shape re-runs those of every line.
func TestStaleUnseenChangedFuncs(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "helper.go"), []byte(strings.Repeat("x\n", 12)), 0o644); err != nil {
		t.Fatal(err)
	}
	// helper.go's line 1 stands for calc.go's line 12 (TestC), line 4 for
	// line 4 (TestA), B's first line 7 for line 8 (TestB), its last line 9
	// for line 16 (TestD), line 11 for line 4.
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		at := func(n int) lang.Stand { return lang.Stand{Lines: []lang.Line{{File: "calc.go", Line: n}}} }
		return map[lang.Line]lang.Stand{{File: "helper.go", Line: 1}: at(12), {File: "helper.go", Line: 4}: at(4), {File: "helper.go", Line: 7}: at(8), {File: "helper.go", Line: 9}: at(16), {File: "helper.go", Line: 11}: at(4)}, nil
	}
	shape := func() lang.Shape {
		return lang.Shape{Skeleton: "s1", Imports: "i1", Funcs: map[string]lang.Func{"A": {Body: "a1", From: 3, To: 5}, "B": {Body: "b1", From: 7, To: 9}}}
	}
	unit := func(test string, from, to int) lang.Unit {
		return lang.Unit{Package: "calc", Test: test, Ran: []lang.Block{{File: "calc.go", From: from, To: to}}}
	}
	every := []string{"TestA", "TestB", "TestC", "TestD"}
	for _, c := range []struct {
		name   string
		change func(s *lang.Shape)
		noWas  bool // no shape in the cached tree
		noNow  bool // no shape now
		want   []string
	}{
		{"a function body", func(s *lang.Shape) { s.Funcs["B"] = lang.Func{Body: "b2", From: 7, To: 9} }, false, false, []string{"TestB", "TestD"}},
		{"a new function", func(s *lang.Shape) { s.Funcs["C"] = lang.Func{Body: "c1", From: 11, To: 12} }, false, false, []string{"TestA"}},
		{"outside the bodies", func(s *lang.Shape) { s.Skeleton = "s2" }, false, false, every},
		{"the imports", func(s *lang.Shape) { s.Imports = "i2" }, false, false, every},
		{"a gone function", func(s *lang.Shape) { delete(s.Funcs, "B") }, false, false, every},
		{"no shape now", func(*lang.Shape) {}, false, true, every},
		{"no shape in either tree", func(*lang.Shape) {}, true, true, every},
		{"no shape before", func(s *lang.Shape) { s.Skeleton, s.Imports = "", "" }, true, false, every},
	} {
		cached := covermap.Cache{
			Tree: covermap.Tree{Files: map[string]string{"helper.go": "h1"}, Shapes: map[string]lang.Shape{}},
			Map:  lang.CoverageMap{Unseen: []string{"helper.go"}, Packages: map[string]string{"calc": "."}, Units: []lang.Unit{unit("TestA", 3, 5), unit("TestB", 7, 9), unit("TestC", 11, 13), unit("TestD", 15, 17)}},
		}
		if !c.noWas {
			cached.Tree.Shapes["helper.go"] = shape()
		}
		s := shape()
		c.change(&s)
		now := covermap.Tree{Files: map[string]string{"helper.go": "h2"}, Shapes: map[string]lang.Shape{}}
		if !c.noNow {
			now.Shapes["helper.go"] = s
		}

		stale, by, all := staleness.StaleWith(cached, now, root, standing, nil)

		ran := map[string]bool{}
		for _, u := range stale {
			ran[u.Test] = true
		}
		if got := slices.Sorted(maps.Keys(ran)); all || !slices.Equal(got, c.want) || by["by_unseen"] != len(c.want) {
			t.Errorf("%s: stale %v, by %v, all %v; want %v by_unseen", c.name, got, by, all, c.want)
		}
	}
}
