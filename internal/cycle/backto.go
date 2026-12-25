package cycle

import (
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

// BackTo: the edit of a test file from old to new puts everything it touches
// back to last, the file at the last green (nil: none there), as the
// adapter's shape sees it (Q85, #1147). A touched function ends with its
// last-green shape, or is gone and was not there; the rest (skeleton and
// imports) stays, ends as last's, or, where the edit takes a function away,
// changes only by what the adapter counts as nothing beside the tests: an
// import leaves with its test, never alone (#1957). What the edit leaves
// alone may differ from last. A file that is last byte for byte again is
// back, with no shape read (#1493).
func BackTo(l lang.Language, last, old, new []byte) bool {
	if string(new) == string(last) {
		return true
	}
	was, err1 := l.Shape(old)
	is, err2 := l.Shape(new)
	var then lang.Shape
	var err3 error
	if last != nil {
		then, err3 = l.Shape(last)
	}
	if errors.Join(err1, err2, err3) != nil {
		return false
	}
	rest := func(s lang.Shape) string { return s.Skeleton + "\n" + s.Imports }
	if rest(is) != rest(was) && rest(is) != rest(then) && (!funcLeaves(was, is) || !nothingBeside(l, old, new)) {
		return false
	}
	for _, funcs := range []map[string]lang.Func{was.Funcs, is.Funcs} {
		for k := range funcs {
			f, ok := is.Funcs[k]
			if g, had := was.Funcs[k]; ok == had && f.Body == g.Body {
				continue // untouched
			}
			if h, there := then.Funcs[k]; ok != there || f.Body != h.Body {
				return false
			}
		}
	}
	return true
}

// funcLeaves: a function of was is gone in is.
func funcLeaves(was, is lang.Shape) bool {
	for k := range was.Funcs {
		if _, ok := is.Funcs[k]; !ok {
			return true
		}
	}
	return false
}

// nothingBeside: the adapter reports that the edit of a test file from old to
// new changes, adds and removes nothing beside the file's functions (#484,
// #1957). False for an adapter that can't tell.
func nothingBeside(l lang.Language, old, new []byte) bool {
	a, ok := l.(lang.Additive)
	if !ok {
		return false
	}
	e, err := a.TestFileEdit(old, new)
	return err == nil && !e.Other && !e.Runs && len(e.Added) == 0 && len(e.Decls) == 0
}
