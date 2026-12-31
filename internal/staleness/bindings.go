package staleness

import (
	"maps"
	"path"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// preBindings says whether was is the tree of a map from before the bindings
// (#2231) while now has them: an import change in it would show nowhere, so
// the map is rebuilt whole, once.
func preBindings(was, now covermap.Tree) bool { return was.Bindings == nil && now.Bindings != nil }

// reboundDecl is a declaration that two trees have and whose bindings
// differ: its key, and its file in each tree.
type reboundDecl struct{ key, was, now string }

// rebound are the declarations of the file p that both trees have and whose
// bindings differ (#2231), sorted by key: their code may be the same, but it
// uses another package. No entry is the empty set of bindings. A declaration
// that moved to another file of its dir is one that both trees have. One that
// only one tree has is changed code already; one that neither tree names, as
// an init of a test file, counts. None if now has no bindings; if only was
// has none, preBindings has rebuilt the map already.
func rebound(was, now covermap.Tree, p string) []reboundDecl {
	if now.Bindings == nil {
		return nil
	}
	keys := map[string]bool{}
	for k := range was.Bindings[p] {
		keys[k] = true
	}
	for k := range now.Bindings[p] {
		keys[k] = true
	}
	var out []reboundDecl
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		at := []reboundDecl{{k, p, p}}
		switch inWas, inNow := was.Declares(p, k), now.Declares(p, k); {
		case inWas && !inNow:
			at = nil
			for _, q := range now.MovedTo(was, p, k) {
				at = append(at, reboundDecl{k, p, q})
			}
		case inNow && !inWas:
			at = nil
			for _, q := range was.MovedTo(now, p, k) {
				at = append(at, reboundDecl{k, q, p})
			}
		}
		for _, d := range at {
			if !slices.Equal(was.Bindings[d.was][k], now.Bindings[d.now][k]) {
				out = append(out, d)
			}
		}
	}
	return out
}

// knownBindings says whether both trees know the bindings of the file p: then
// a changed import of it acts only through them (#2231).
func knownBindings(was, now covermap.Tree, p string) bool {
	return was.Bindings[p] != nil && now.Bindings[p] != nil
}

// bindingChanges adds what the changed bindings of the production file p
// change: a function counts as changed, and any other declaration as a change
// outside function bodies, but for a const or a type, which reboundLines
// answers. A changed import of a file whose bindings are not known counts as
// such a change too, if the trees have bindings.
func bindingChanges(c covermap.Cache, p string, now covermap.Tree, dirs map[string]bool, changed []lang.Block) []lang.Block {
	was, ok := c.Tree.Shapes[p]
	is, ok2 := now.Shapes[p]
	if ok && ok2 && now.Bindings != nil && !knownBindings(c.Tree, now, p) && was.Imports != is.Imports {
		dirs[path.Dir(p)] = true
	}
	for _, d := range rebound(c.Tree, now, p) {
		decls := now.DeclsOf(d.now, d.key)
		if f, ok := c.Tree.Shapes[d.was].Funcs[d.key]; ok {
			changed = append(changed, lang.Block{File: d.was, From: f.From, To: f.To})
		} else if len(decls) == 0 || slices.ContainsFunc(decls, func(o lang.Decl) bool { return !answered[o.Kind] }) {
			dirs[path.Dir(p)] = true
		}
	}
	return changed
}

// testBindingChanges adds what the changed bindings of the test file p change:
// a test counts as changed, and any other declaration re-runs the package
// whole.
func testBindingChanges(c covermap.Cache, p string, now covermap.Tree, tests map[lang.UnitID]bool, whole map[string]bool) {
	for _, d := range rebound(c.Tree, now, p) {
		pkg, found := covermap.PackageOf(c.Map.Packages, p)
		if !found {
			return // no package runs it; changes rebuilds the map if its content changed
		}
		if _, ok := now.Tests[p].Tests[d.key]; ok {
			tests[lang.UnitID{pkg, d.key}] = true
		} else {
			whole[pkg] = true
		}
	}
}
