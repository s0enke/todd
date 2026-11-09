package check

import (
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

// onlyAdds: the edit from old to new of a test file keeps everything but its
// tests and only adds what no old test can use (#298).
func onlyAdds(l lang.Language, old, new []byte) (bool, error) {
	helpers, other, err := nonTestChanges(l, old, new)
	return len(helpers) == 0 && !other, err
}

// nonTestChanges: the lines, in old, of the helpers the edit to new of a
// test file changes, and whether it changes anything else next to the tests
// than adding what no old test can use (#298). A language that can't tell
// compares everything but the tests as text.
func nonTestChanges(l lang.Language, old, new []byte) (helpers map[int]bool, other bool, err error) {
	if a, ok := l.(lang.Additive); ok {
		return a.NonTestChanges(old, new)
	}
	was, err1 := l.NonTests(old)
	now, err2 := l.NonTests(new)
	return nil, was != now, errors.Join(err1, err2)
}
