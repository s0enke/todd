package lang

import "errors"

// SameCode: old and new are the same code, as the adapter's shape sees it
// (Q85): the same skeleton, imports and function bodies, line numbers
// aside. No test can change, so nothing runs. A new file (no old), or a
// version that does not parse, has no shape to compare.
func SameCode(l Language, old, new []byte) bool {
	was, err1 := l.Shape(old)
	is, err2 := l.Shape(new)
	if errors.Join(err1, err2) != nil || was.Skeleton != is.Skeleton || was.Imports != is.Imports || len(was.Funcs) != len(is.Funcs) {
		return false
	}
	for k, f := range was.Funcs {
		if is.Funcs[k].Body != f.Body {
			return false
		}
	}
	return true
}
