package covermap

import "github.com/s0enke/todd/internal/lang"

// DeclIdentity is the identity of a declaration: everything but where it is, its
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
// nothing. A taken map or an adapter without declarations can't tell.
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
