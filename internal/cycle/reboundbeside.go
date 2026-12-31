package cycle

import (
	"errors"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// ReboundBeside: the edit of the test file from old to new changes the
// bindings of a function that it leaves alone, and the code of that function
// is not that of last, the file at the last green (nil: none there). BackTo
// compares only code, so it takes the function for untouched (#2232). It needs
// no such answer for the code outside functions: with other imports BackTo
// asks for that of last, or for an import that only leaves with its test.
// bindings are those of the trees before and after the edit. It is called
// only if the imports change beside such a function. A file that the bindings
// do not know counts as changed; an adapter without bindings says nothing.
func ReboundBeside(l lang.Language, file string, last, old, new []byte, bindings func() (was, is lang.Bindings, err error)) (bool, error) {
	was, err1 := l.Shape(old)
	is, err2 := l.Shape(new)
	var then lang.Shape
	var err3 error
	if last != nil {
		then, err3 = l.Shape(last)
	}
	if errors.Join(err1, err2, err3) != nil || was.Imports == is.Imports {
		return false, nil // one that does not parse is not back already (BackTo)
	}
	var beside []string
	for k, f := range is.Funcs {
		g, had := was.Funcs[k]
		h, there := then.Funcs[k]
		if had && f.Body == g.Body && (!there || f.Body != h.Body) {
			beside = append(beside, k)
		}
	}
	if len(beside) == 0 {
		return false, nil
	}
	before, after, err := bindings()
	if err != nil || after == nil {
		return false, err
	}
	return before[file] == nil || after[file] == nil || slices.ContainsFunc(beside, func(k string) bool {
		return !slices.Equal(before[file][k], after[file][k])
	}), nil
}
