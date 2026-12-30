package covcache

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// preBindings says whether was is the tree of a map from before the bindings
// (#2231) while now has them: an import change in it would show nowhere, so
// the map is rebuilt whole, once.
func preBindings(was, now Tree) bool { return was.Bindings == nil && now.Bindings != nil }

// rebound are the keys of the declarations of the file p that both trees have
// and whose bindings differ (#2231), sorted: their code may be the same, but
// it uses another package. No entry is the empty set of bindings. A
// declaration that only one tree has is changed code already; one that neither
// tree names, as an init of a test file, counts. None if a tree has no
// bindings.
func rebound(was, now Tree, p string) []string {
	if was.Bindings == nil || now.Bindings == nil {
		return nil
	}
	wb, nb := was.Bindings[p], now.Bindings[p]
	keys := map[string]bool{}
	for k := range wb {
		keys[k] = true
	}
	for k := range nb {
		keys[k] = true
	}
	maps.DeleteFunc(keys, func(k string, _ bool) bool {
		return slices.Equal(wb[k], nb[k]) || was.declares(p, k) != now.declares(p, k)
	})
	return slices.Sorted(maps.Keys(keys))
}

// declares says whether the file p of t has a declaration with this key.
func (t Tree) declares(p, key string) bool {
	_, isFunc := t.Shapes[p].Funcs[key]
	_, isTest := t.Tests[p].Tests[key]
	return isFunc || isTest || slices.ContainsFunc(slices.Concat(t.Decls[p], t.Tests[p].Decls), func(d lang.Decl) bool {
		return d.Func == key || slices.Contains(strings.Fields(d.Names), key)
	})
}

// knownBindings says whether both trees know the bindings of the file p: then
// a changed import of it acts only through them (#2231).
func knownBindings(was, now Tree, p string) bool {
	return was.Bindings[p] != nil && now.Bindings[p] != nil
}

// bindingChanges adds what the changed bindings of the production file p
// change: a function counts as changed, and any other declaration as a change
// outside function bodies. So does a changed import of a file whose bindings
// are not known, if the trees have bindings.
// ponytail: a const or a type re-runs its package; the lines standing for it
// (Q115) would re-run fewer.
func bindingChanges(c Cache, p string, now Tree, dirs map[string]bool, changed []lang.Block) []lang.Block {
	was := c.Tree.Shapes[p]
	if now.Bindings != nil && !knownBindings(c.Tree, now, p) && was.Imports != now.Shapes[p].Imports {
		dirs[path.Dir(p)] = true
	}
	for _, k := range rebound(c.Tree, now, p) {
		if f, ok := was.Funcs[k]; ok {
			changed = append(changed, lang.Block{File: p, From: f.From, To: f.To})
		} else {
			dirs[path.Dir(p)] = true
		}
	}
	return changed
}

// testBindingChanges adds what the changed bindings of the test file p change:
// a test counts as changed, and any other declaration re-runs the package
// whole.
func testBindingChanges(c Cache, p string, now Tree, tests map[lang.UnitID]bool, whole map[string]bool) {
	for _, k := range rebound(c.Tree, now, p) {
		pkg, found := PackageOf(c.Map.Packages, p)
		if !found {
			return // no package runs it; changes rebuilds the map if its content changed
		}
		if _, ok := now.Tests[p].Tests[k]; ok {
			tests[lang.UnitID{pkg, k}] = true
		} else {
			whole[pkg] = true
		}
	}
}
