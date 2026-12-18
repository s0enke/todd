package cycle

import (
	"errors"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// OwnTouched: the tests the edit of a test file from old to new touches and
// keeps, sorted, when each test it touches is this cycle's, its version
// before the edit not the last green's (last: the file there, nil if
// none), and the edit leaves the rest of the file alone (#1403). False if
// the edit adds a test, touches a test of the last green, keeps none it
// touches, or a version does not parse.
func OwnTouched(l lang.Language, last, old, new []byte) ([]string, bool) {
	was, err1 := l.Tests(old)
	is, err2 := l.Tests(new)
	then := map[string]string{}
	var err3 error
	if last != nil {
		then, err3 = l.Tests(last)
	}
	restWas, err4 := l.NonTests(old)
	restIs, err5 := l.NonTests(new)
	if errors.Join(err1, err2, err3, err4, err5) != nil || restWas != restIs {
		return nil, false
	}
	var kept []string
	for _, name := range slices.Sorted(maps.Keys(was)) {
		if is[name] == was[name] {
			continue // untouched: a test's source is never empty
		}
		if lastBody, there := then[name]; there && lastBody == was[name] {
			return nil, false // the last green's test
		}
		if _, stays := is[name]; stays {
			kept = append(kept, name)
		}
	}
	for name := range is {
		if _, had := was[name]; !had {
			return nil, false // an added test has no red step before
		}
	}
	return kept, kept != nil
}

// OthersChanged: the test file new holds, besides names, a test added or
// changed against last (the file at the last green, nil if none), or its
// other code differs from last's, so broken code in a run of names may come
// from it (#1403). A version that does not parse counts as changed. A file
// new since then goes to othersAdded (#1538).
func OthersChanged(l lang.Language, last, new []byte, names []string) bool {
	if last == nil {
		return othersAdded(l, new, names)
	}
	then, err1 := l.Tests(last)
	is, err2 := l.Tests(new)
	restThen, err3 := l.NonTests(last)
	restIs, err4 := l.NonTests(new)
	if errors.Join(err1, err2, err3, err4) != nil || restThen != restIs {
		return true
	}
	for name, body := range is {
		if then[name] != body && !slices.Contains(names, name) {
			return true
		}
	}
	return false
}

// othersAdded: the test file new, new since the last green, holds a test
// besides names, or code next to its tests: what the adapter's TestFileEdit
// reports for the edit that deletes the file (#1538). That direction names
// every part, where adding one may leave Added empty (a var, an Example, a
// method on an old type: roborev 1579). An adapter without TestFileEdit, or
// a version that does not parse, counts as changed.
func othersAdded(l lang.Language, new []byte, names []string) bool {
	a, ok := l.(lang.Additive)
	if !ok {
		return true
	}
	e, err1 := a.TestFileEdit(new, nil)
	is, err2 := l.Tests(new)
	if errors.Join(err1, err2) != nil || e.Other || len(e.Helpers) > 0 || len(e.Decls) > 0 {
		return true
	}
	for name := range is {
		if !slices.Contains(names, name) {
			return true
		}
	}
	return false
}
