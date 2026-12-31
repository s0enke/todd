package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// What the stale rule does at the edges of the bindings (#2231): a file that
// only one tree knows, a key that no declaration has, and a declaration that
// one tree has in another file or in another dir.
func TestStaleReboundEdges(t *testing.T) {
	bad := func(name string) []lang.Binding { return []lang.Binding{{Name: name, Path: "m/bad"}} }
	newImport := func(n *covermap.Tree) {
		n.Files["a/f.go"] = "2"
		s := n.Shapes["a/f.go"]
		s.Imports = "x bad"
		n.Shapes["a/f.go"] = s
	}
	for _, c := range []struct {
		name  string
		kept  func(*covermap.Tree)
		now   func(*covermap.Tree)
		stale []string
	}{
		{"a changed import, both trees know the file", nil, newImport, nil},
		{"a changed import, only the kept tree knows the file", nil, func(n *covermap.Tree) {
			newImport(n)
			delete(n.Bindings, "a/f.go")
		}, []string{"m/a:TestF"}},
		{"a changed import, only the new tree knows the file", func(n *covermap.Tree) { delete(n.Bindings, "a/f.go") }, newImport, []string{"m/a:TestF"}},
		{"a key of a test file that no declaration has", nil, func(n *covermap.Tree) { n.Bindings["a/a_test.go"]["init"] = bad("x.Init") }, []string{"m/a:"}},
		{"a key of a production file that no declaration has", nil, func(n *covermap.Tree) { n.Bindings["a/f.go"]["init"] = bad("x.Init") }, []string{"m/a:TestF"}},
		{"a moved const that got its first binding", func(n *covermap.Tree) { delete(n.Bindings["a/one.go"], "K") }, func(n *covermap.Tree) {
			moveConst(n)
			n.Bindings["a/two.go"]["K"] = bad("x.K")
		}, []string{"m/b:TestK"}},
		{"a const that is gone, and the same one in another dir", constInB, func(n *covermap.Tree) {
			constInB(n)
			n.Files["a/one.go"] = "2"
			n.Shapes["a/one.go"] = lang.Shape{Skeleton: "one2"}
			n.Decls["a/one.go"] = []lang.Decl{placedClause, placedType}
			delete(n.Bindings["a/one.go"], "K")
		}, nil},
		{"a file that is gone, its const moved", nil, func(n *covermap.Tree) {
			moveConst(n)
			n.Bindings["a/two.go"]["K"] = bad("x.K")
			delete(n.Files, "a/one.go")
			delete(n.Shapes, "a/one.go")
			delete(n.Decls, "a/one.go")
			delete(n.Bindings, "a/one.go")
		}, []string{"m/a:TestF", "m/b:TestK"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			kept, now := placedMap(), placedMap().Tree
			if c.kept != nil {
				c.kept(&kept.Tree)
			}
			c.now(&now)
			standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
				at := map[lang.Line]lang.Stand{}
				for _, l := range lines {
					at[l] = lang.Stand{Lines: []lang.Line{{File: "b/b.go", Line: 6}}}
				}
				return at, nil
			}

			stale, _, all := staleness.StaleWith(kept, now, "", standing, func([]lang.Line) ([]lang.Line, error) { return nil, nil })

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			slices.Sort(got)
			if !slices.Equal(got, c.stale) || all {
				t.Errorf("got %v (all: %v), want %v", got, all, c.stale)
			}
		})
	}
}

// constInB declares the const K in b.go too, by a name of m/bad.
func constInB(n *covermap.Tree) {
	n.Decls["b/b.go"] = []lang.Decl{placedClause, placedConst}
	n.Bindings["b/b.go"]["K"] = []lang.Binding{{Name: "x.K", Path: "m/bad"}}
}
