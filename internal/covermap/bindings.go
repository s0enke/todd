package covermap

import (
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Declares says whether the file p of t has a declaration with this key.
func (t Tree) Declares(p, key string) bool {
	_, isFunc := t.Shapes[p].Funcs[key]
	_, isTest := t.Tests[p].Tests[key]
	return isFunc || isTest || len(t.DeclsOf(p, key)) > 0
}

// DeclsOf are the declarations with this key in the file p of t.
func (t Tree) DeclsOf(p, key string) []lang.Decl {
	return slices.DeleteFunc(slices.Concat(t.Decls[p], t.Tests[p].Decls), func(d lang.Decl) bool {
		return d.Func != key && !slices.Contains(strings.Fields(d.Names), key)
	})
}

// MovedTo are the files in the dir of p that have in t the declaration that
// other has in p under this key, the same by its identity.
func (t Tree) MovedTo(other Tree, p, key string) []string {
	same := map[lang.Decl]bool{}
	for _, d := range other.DeclsOf(p, key) {
		same[DeclIdentity(d)] = true
	}
	var files []string
	for _, q := range slices.Sorted(maps.Keys(t.Files)) {
		if path.Dir(q) == path.Dir(p) && slices.ContainsFunc(t.DeclsOf(q, key), func(d lang.Decl) bool { return same[DeclIdentity(d)] }) {
			files = append(files, q)
		}
	}
	return files
}
