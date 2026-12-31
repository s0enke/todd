package covcache

import (
	"maps"
	"path"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// answered are the kinds of declaration whose change only the tests that
// cover it see (Q115): a const's (#1442) and a type's (#1443).
var answered = map[string]bool{"const": true, "type": true}

// answeredChanged are the lines, in now, of the consts and of the types that
// the production files of dir declare otherwise than in was, and whether
// each declaration that differs there is a changed or removed const or
// type (Q115, #1442, #1443): those make stale only the tests that cover
// their lines. Compared per dir, so a declaration moved to another file of
// it is unchanged; a function both have, by its key, is compared on its
// own, by its body in Shape's Funcs. A declaration of a map from before
// #1441 has no kind: it differs as any other.
func answeredChanged(was, now Tree, dir string) (consts, types []lang.Line, ok bool) {
	type placed struct {
		file string
		decl lang.Decl
	}
	in := func(t Tree) []placed {
		var out []placed
		for _, p := range slices.Sorted(maps.Keys(t.Decls)) {
			if path.Dir(p) == dir {
				for _, d := range t.Decls[p] {
					out = append(out, placed{p, d})
				}
			}
		}
		return out
	}
	keys := func(ds []placed) map[string]bool {
		k := map[string]bool{}
		for _, x := range ds {
			k[x.decl.Func] = x.decl.Func != ""
		}
		return k
	}
	wd, nd := in(was), in(now)
	wk, nk := keys(wd), keys(nd)
	left := map[lang.Decl]int{}
	for _, x := range wd {
		if !nk[x.decl.Func] {
			left[DeclIdentity(x.decl)]++
		}
	}
	lines := map[string][]lang.Line{} // by kind
	for _, x := range nd {
		k := DeclIdentity(x.decl)
		switch {
		case wk[x.decl.Func]: // its body is Shape's question
		case left[k] > 0:
			left[k]--
		case !answered[x.decl.Kind]:
			return nil, nil, false
		default:
			for n := x.decl.Lines[0]; n <= x.decl.Lines[1]; n++ {
				lines[x.decl.Kind] = append(lines[x.decl.Kind], lang.Line{File: x.file, Line: n})
			}
		}
	}
	for _, x := range wd { // what is left of was differs: gone or changed
		if left[DeclIdentity(x.decl)] > 0 && !answered[x.decl.Kind] {
			return nil, nil, false
		}
	}
	return lines["const"], lines["type"], true
}

// removedOnly says whether is keeps each declaration of was or lost it
// removable, and adds none, each copy counted (Q90). A cache without
// declarations can't tell.
func removedOnly(was, is []lang.Decl) bool {
	if was == nil {
		return false
	}
	left := map[lang.Decl]int{}
	for _, d := range was {
		left[DeclIdentity(d)]++
	}
	for _, d := range is {
		k := DeclIdentity(d)
		if left[k] == 0 {
			return false // new, or one more copy
		}
		left[k]--
	}
	for d, n := range left {
		if n > 0 && !d.Removable {
			return false
		}
	}
	return true
}

// DeclIdentity is a declaration's DeclIdentity: everything but where it is, its
// kind and its names, which its source holds. A moved declaration keeps it,
// and so does one a stored map from before #1441 has without kind and lines,
// or from before #2231 without names.
func DeclIdentity(d lang.Decl) lang.Decl {
	d.Kind, d.Lines, d.Names = "", [2]int{}, ""
	return d
}

// AddedOnly says whether is keeps each declaration of was and adds only
// addable ones, each copy counted, an import only of a path in used, a
// method only on a type it adds (Q95). fresh: the file is new, was is
// nothing. A cache or an adapter without declarations can't tell.
func AddedOnly(was, is []lang.Decl, fresh bool, used map[string]bool) bool {
	if is == nil || was == nil && !fresh {
		return false
	}
	left := map[lang.Decl]int{}
	for _, d := range was {
		left[DeclIdentity(d)]++
	}
	var added []lang.Decl
	types := map[string]bool{} // the added ones
	for _, d := range is {
		if k := DeclIdentity(d); left[k] > 0 {
			left[k]--
			continue
		}
		added = append(added, d)
		types[d.Type] = true
	}
	for _, d := range added {
		if !d.Addable || d.Import != "" && !used[d.Import] || d.Receiver != "" && !types[d.Receiver] {
			return false // its kind may run for old tests, it links a new package, or an old test may call it
		}
	}
	for _, n := range left {
		if n > 0 {
			return false // changed or gone
		}
	}
	return true
}

// NewOnlyAdds says whether is, a new file's declarations, only adds what
// no old test can use, an import only of a path in used (Q95, #165).
func NewOnlyAdds(is []lang.Decl, used map[string]bool) bool {
	return AddedOnly(nil, is, true, used)
}

// importsOf are the paths decls import: for a new production file, whether
// they link new code is ImportsChanged's question (#720).
func importsOf(decls []lang.Decl) map[string]bool {
	paths := map[string]bool{}
	for _, d := range decls {
		paths[d.Import] = true
	}
	return paths
}

// withoutImports are decls but their imports; nil stays nil, a list the
// adapter could not give.
func withoutImports(decls []lang.Decl) []lang.Decl {
	return slices.DeleteFunc(slices.Clone(decls), func(d lang.Decl) bool { return d.Import != "" })
}

// grewOnly says whether is, an old production file's declarations now,
// keeps each of was's declarations and adds only addable ones (#764, as
// #720 for a new file). A function both have, by its key, is compared on
// its own, by its body in Shape's Funcs. An import is ImportsChanged's
// question. A cache or an adapter without declarations can't tell: nil
// stays nil.
func grewOnly(was, is []lang.Decl) bool {
	keys := func(ds []lang.Decl) map[string]bool {
		k := map[string]bool{}
		for _, d := range ds {
			k[d.Func] = d.Func != ""
		}
		return k
	}
	wk, ik := keys(was), keys(is)
	both := func(d lang.Decl) bool { return wk[d.Func] && ik[d.Func] }
	was = slices.DeleteFunc(slices.Clone(was), both)
	is = slices.DeleteFunc(slices.Clone(is), both)
	return AddedOnly(was, is, false, importsOf(is))
}
