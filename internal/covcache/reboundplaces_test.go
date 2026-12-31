package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

var placedClause = lang.Decl{Source: "package a", Removable: true, Addable: true}

var placedConst = lang.Decl{Kind: "const", Source: "const K = x.K", Removable: true, Addable: true, Names: "K", Lines: [2]int{5, 5}}

var placedType = lang.Decl{Kind: "type", Source: "type T x.T", Removable: true, Addable: true, Type: "T", Names: "T", Lines: [2]int{7, 7}}

var placedHelper = lang.Decl{Kind: "func", Source: "func helper() { x.Help() }", Removable: true, Addable: true, Func: "helper"}

var placedF = lang.Decl{Kind: "func", Source: "func F()", Removable: true, Addable: true, Func: "F"}

// placedMap is a kept map with two packages. In m/a, one.go declares the
// const K and the type T, both by a name of m/good, and no test runs a line
// of it; TestF runs F of f.go. TestK of m/b runs a line that stands for K
// and for T.
func placedMap() covermap.Cache {
	from := func(name string) []lang.Binding { return []lang.Binding{{Name: name, Path: "m/good"}} }
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"a/f.go": "1", "a/one.go": "1", "a/two.go": "1", "a/a_test.go": "1", "a/b_test.go": "1", "b/b.go": "1"},
			Shapes: map[string]lang.Shape{
				"a/f.go":   {Skeleton: "f", Funcs: map[string]lang.Func{"F": {Body: "f", From: 3, To: 5}}},
				"a/one.go": {Skeleton: "one"},
				"a/two.go": {Skeleton: "two"},
				"b/b.go":   {Skeleton: "b", Funcs: map[string]lang.Func{"Get": {Body: "get", From: 5, To: 7}}},
			},
			Decls: map[string][]lang.Decl{"a/f.go": {placedClause, placedF}, "a/one.go": {placedClause, placedConst, placedType}, "a/two.go": {placedClause}},
			Tests: map[string]covermap.TestFile{
				"a/a_test.go": {NonTests: "helper", Tests: map[string]string{"TestF": "f", "TestGone": "gone"}, Decls: []lang.Decl{placedClause, placedHelper}},
				"a/b_test.go": {NonTests: "none", Tests: map[string]string{}, Decls: []lang.Decl{placedClause}},
			},
			Bindings: lang.Bindings{
				"a/f.go":      {},
				"a/one.go":    {"K": from("x.K"), "T": from("x.T")},
				"a/two.go":    {},
				"a/a_test.go": {"helper": from("x.Help"), "TestGone": from("x.Gone")},
				"a/b_test.go": {},
				"b/b.go":      {},
			},
		},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/a": "a", "m/b": "b"},
			Units: []lang.Unit{
				{Package: "m/a", Test: "TestF", Ran: []lang.Block{{File: "a/f.go", From: 3, To: 5}}},
				{Package: "m/b", Test: "TestK", Ran: []lang.Block{{File: "b/b.go", From: 5, To: 7}}},
			},
		},
	}
}

// moveConst moves the const K from one.go to two.go, with its bindings.
func moveConst(n *covermap.Tree) {
	n.Files["a/one.go"], n.Files["a/two.go"] = "2", "2"
	n.Shapes["a/one.go"], n.Shapes["a/two.go"] = lang.Shape{Skeleton: "one2"}, lang.Shape{Skeleton: "two2"}
	n.Decls["a/one.go"], n.Decls["a/two.go"] = []lang.Decl{placedClause, placedType}, []lang.Decl{placedClause, placedConst}
	n.Bindings["a/two.go"]["K"] = n.Bindings["a/one.go"]["K"]
	delete(n.Bindings["a/one.go"], "K")
}

// moveHelper moves the helper from a_test.go to b_test.go, with its bindings.
func moveHelper(n *covermap.Tree) {
	n.Files["a/a_test.go"], n.Files["a/b_test.go"] = "2", "2"
	n.Tests["a/a_test.go"] = covermap.TestFile{NonTests: "none", Tests: map[string]string{"TestF": "f", "TestGone": "gone"}, Decls: []lang.Decl{placedClause}}
	n.Tests["a/b_test.go"] = covermap.TestFile{NonTests: "helper", Tests: map[string]string{}, Decls: []lang.Decl{placedClause, placedHelper}}
	n.Bindings["a/b_test.go"]["helper"] = n.Bindings["a/a_test.go"]["helper"]
	delete(n.Bindings["a/a_test.go"], "helper")
}

// A const or a type with another binding makes stale the tests that cover it
// (Q115), and a declaration that moved to another file of its dir compares
// with the place that it had (#2231). A declaration that is new or gone is no
// changed binding.
func TestStaleReboundPlaces(t *testing.T) {
	bad := func(name string) []lang.Binding { return []lang.Binding{{Name: name, Path: "m/bad"}} }
	for _, c := range []struct {
		name  string
		kept  func(*covermap.Cache)
		now   func(*covermap.Tree)
		none  bool // no standing answer
		stale []string
	}{
		{"a const", nil, func(n *covermap.Tree) { n.Bindings["a/one.go"]["K"] = bad("x.K") }, false, []string{"m/b:TestK"}},
		{"a type", nil, func(n *covermap.Tree) { n.Bindings["a/one.go"]["T"] = bad("x.T") }, false, []string{"m/b:TestK"}},
		{"a const, no standing answer", nil, func(n *covermap.Tree) { n.Bindings["a/one.go"]["K"] = bad("x.K") }, true, []string{"m/a:TestF"}},
		{"a moved const", nil, func(n *covermap.Tree) {
			moveConst(n)
			n.Bindings["a/two.go"]["K"] = bad("x.K")
		}, false, []string{"m/b:TestK"}},
		{"a moved const that lost its bindings", nil, func(n *covermap.Tree) {
			moveConst(n)
			delete(n.Bindings["a/two.go"], "K")
		}, false, []string{"m/b:TestK"}},
		{"a moved const with equal bindings", nil, moveConst, false, nil},
		{"a moved helper of a test", nil, func(n *covermap.Tree) {
			moveHelper(n)
			n.Bindings["a/b_test.go"]["helper"] = bad("x.Help")
		}, false, []string{"m/a:"}},
		{"a moved helper of a test with equal bindings", nil, moveHelper, false, nil},
		{"a new function", nil, func(n *covermap.Tree) {
			n.Files["a/f.go"] = "2"
			n.Shapes["a/f.go"] = lang.Shape{Skeleton: "f", Funcs: map[string]lang.Func{"F": {Body: "f", From: 3, To: 5}, "G": {Body: "g", From: 7, To: 9}}}
			n.Decls["a/f.go"] = []lang.Decl{placedClause, placedF, {Kind: "func", Source: "func G()", Removable: true, Addable: true, Func: "G"}}
			n.Bindings["a/f.go"]["G"] = bad("x.G")
		}, false, nil},
		{"a test that is gone", nil, func(n *covermap.Tree) {
			n.Files["a/a_test.go"] = "2"
			n.Tests["a/a_test.go"] = covermap.TestFile{NonTests: "helper", Tests: map[string]string{"TestF": "f"}, Decls: []lang.Decl{placedClause, placedHelper}}
			delete(n.Bindings["a/a_test.go"], "TestGone")
		}, false, nil},
		{"a file whose bindings neither tree knows", func(c *covermap.Cache) { delete(c.Tree.Bindings, "a/f.go") }, func(n *covermap.Tree) { delete(n.Bindings, "a/f.go") }, false, nil},
		{"a tree without bindings, a kept map with them", nil, func(n *covermap.Tree) { n.Bindings = nil }, false, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			kept, now := placedMap(), placedMap().Tree
			if c.kept != nil {
				c.kept(&kept)
			}
			c.now(&now)
			standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
				at := map[lang.Line]lang.Stand{}
				for _, l := range lines {
					at[l] = lang.Stand{Lines: []lang.Line{{File: "b/b.go", Line: 6}}}
				}
				return at, nil
			}
			if c.none {
				standing = nil
			}

			stale, _, all := staleness.StaleWith(kept, now, "", standing, func([]lang.Line) ([]lang.Line, error) { return nil, nil })

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if !slices.Equal(got, c.stale) || all {
				t.Errorf("got %v (all: %v), want %v", got, all, c.stale)
			}
		})
	}
}
