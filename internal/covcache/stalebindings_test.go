package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// boundMap is a kept map whose tree has bindings (#2231): in a.go, Do calls
// x.F, Other calls nothing of another package, and the var v is made by x.New.
// In a_test.go, TestDo calls y.Check and the helper calls y.Help.
func boundMap() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"a/a.go": "1", "a/a_test.go": "1"},
			Shapes: map[string]lang.Shape{"a/a.go": {Skeleton: "s", Imports: "x good", Funcs: map[string]lang.Func{
				"Do":    {Body: "do", From: 5, To: 7},
				"Other": {Body: "other", From: 9, To: 11},
			}}},
			Decls: map[string][]lang.Decl{"a/a.go": boundDecls("m/good")},
			Tests: map[string]covermap.TestFile{"a/a_test.go": boundTests("m/good")},
			Bindings: lang.Bindings{
				"a/a.go":      {"Do": {{Name: "x.F", Path: "m/good"}}, "v": {{Name: "x.New", Path: "m/good"}}},
				"a/a_test.go": {"TestDo": {{Name: "y.Check", Path: "m/good"}}, "helper": {{Name: "y.Help", Path: "m/good"}}},
			},
		},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/a": "a"},
			Units: []lang.Unit{
				{Package: "m/a", Test: "TestDo", Ran: []lang.Block{{File: "a/a.go", From: 6, To: 6}}},
				{Package: "m/a", Test: "TestOther", Ran: []lang.Block{{File: "a/a.go", From: 10, To: 10}}},
			},
		},
	}
}

func boundDecls(imported string) []lang.Decl {
	return []lang.Decl{
		{Source: "package a", Removable: true, Addable: true},
		{Kind: "import", Source: `x "` + imported + `"`, Removable: true, Addable: true, Import: imported},
		{Kind: "var", Source: "var v = x.New()", Names: "v"},
		{Kind: "func", Source: "func Do()", Func: "Do"},
		{Kind: "func", Source: "func Other()", Func: "Other"},
	}
}

func boundTests(imported string) covermap.TestFile {
	return covermap.TestFile{NonTests: "imports " + imported, Tests: map[string]string{"TestDo": "do", "TestOther": "other"}, Decls: []lang.Decl{
		{Kind: "import", Source: `y "` + imported + `"`, Removable: true, Addable: true, Import: imported},
		{Kind: "func", Source: "func helper()", Removable: true, Addable: true, Func: "helper"},
	}}
}

// swapped is the import of a.go set to m/bad.
func swapped(n *covermap.Tree) {
	n.Files["a/a.go"] = "2"
	s := n.Shapes["a/a.go"]
	s.Imports = "x bad"
	n.Shapes["a/a.go"] = s
	n.Decls["a/a.go"] = boundDecls("m/bad")
}

// A declaration whose bindings differ counts as changed code, and a changed
// import counts for nothing else (#2231): it acts through the declarations
// that use it.
func TestStaleBindings(t *testing.T) {
	both := []string{"m/a:TestDo", "m/a:TestOther"}
	for _, c := range []struct {
		name  string
		kept  func(*covermap.Cache)
		now   func(*covermap.Tree)
		stale []string
		all   bool
	}{
		{"another import, equal bindings", nil, swapped, []string{}, false},
		{"another package behind the name that one function uses", nil, func(n *covermap.Tree) {
			swapped(n)
			n.Bindings["a/a.go"]["Do"] = []lang.Binding{{Name: "x.F", Path: "m/bad"}}
		}, []string{"m/a:TestDo"}, false},
		{"the first binding of a function", nil, func(n *covermap.Tree) {
			swapped(n)
			n.Bindings["a/a.go"]["Other"] = []lang.Binding{{Name: "F", Path: "m/bad"}}
		}, []string{"m/a:TestOther"}, false},
		{"the last binding of a function gone", nil, func(n *covermap.Tree) {
			swapped(n)
			delete(n.Bindings["a/a.go"], "Do")
		}, []string{"m/a:TestDo"}, false},
		{"another binding in a file with the same content", nil, func(n *covermap.Tree) {
			n.Bindings["a/a.go"]["Do"] = []lang.Binding{{Name: "x.F", Path: "m/bad"}}
		}, []string{"m/a:TestDo"}, false},
		{"another binding of a var", nil, func(n *covermap.Tree) {
			swapped(n)
			n.Bindings["a/a.go"]["v"] = []lang.Binding{{Name: "x.New", Path: "m/bad"}}
		}, both, false},
		{"the last binding of a var gone", nil, func(n *covermap.Tree) {
			delete(n.Bindings["a/a.go"], "v")
		}, both, false},
		{"a new type with a binding", nil, func(n *covermap.Tree) {
			n.Files["a/a.go"] = "2"
			s := n.Shapes["a/a.go"]
			s.Skeleton = "s2"
			n.Shapes["a/a.go"] = s
			n.Decls["a/a.go"] = append(boundDecls("m/good"), lang.Decl{Kind: "type", Source: "type T x.T", Addable: true, Type: "T", Names: "T"})
			n.Bindings["a/a.go"]["T"] = []lang.Binding{{Name: "x.T", Path: "m/good"}}
		}, []string{}, false},
		{"another binding of a test", nil, func(n *covermap.Tree) {
			n.Files["a/a_test.go"] = "2"
			n.Bindings["a/a_test.go"]["TestDo"] = []lang.Binding{{Name: "y.Check", Path: "m/bad"}}
		}, []string{"m/a:TestDo"}, false},
		{"a blank import of a test file that links another package, equal bindings", nil, func(n *covermap.Tree) {
			n.Files["a/a_test.go"] = "2"
			f := boundTests("m/good")
			f.NonTests = "imports m/good and m/hook"
			f.Decls = append(f.Decls, lang.Decl{Kind: "import", Source: `_ "m/hook"`, Import: "m/hook"})
			n.Tests["a/a_test.go"] = f
		}, []string{"m/a:"}, false},
		{"another binding of a test's helper", nil, func(n *covermap.Tree) {
			n.Files["a/a_test.go"] = "2"
			n.Tests["a/a_test.go"] = boundTests("m/bad")
			n.Bindings["a/a_test.go"]["helper"] = []lang.Binding{{Name: "y.Help", Path: "m/bad"}}
		}, []string{"m/a:"}, false},
		{"another import of a file whose bindings are not known", func(c *covermap.Cache) { delete(c.Tree.Bindings, "a/a.go") }, func(n *covermap.Tree) {
			swapped(n)
			delete(n.Bindings, "a/a.go")
		}, both, false},
		{"a kept map without bindings", func(c *covermap.Cache) { c.Tree.Bindings = nil }, swapped, []string{}, true},
		{"an adapter without bindings", func(c *covermap.Cache) { c.Tree.Bindings = nil }, func(n *covermap.Tree) {
			swapped(n)
			n.Bindings = nil
		}, []string{}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			kept, now := boundMap(), boundMap().Tree
			if c.kept != nil {
				c.kept(&kept)
			}
			c.now(&now)

			stale, all := staleness.StaleThrough(kept, now, "", nil)

			got := []string{}
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			slices.Sort(got)
			if !slices.Equal(got, c.stale) || all != c.all {
				t.Errorf("got %v (all: %v), want %v (all: %v)", got, all, c.stale, c.all)
			}
		})
	}
}
