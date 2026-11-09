package check

import (
	"errors"

	"github.com/s0enke/todd/internal/lang"
)

// onlyAdds: the edit from old to new of a test file keeps everything but its
// tests and only adds what no old test can use (#298). A language that can't
// tell compares everything but the tests as text.
func onlyAdds(l lang.Language, old, new []byte) (bool, error) {
	if a, ok := l.(lang.Additive); ok {
		return a.OnlyAdds(old, new)
	}
	was, err1 := l.NonTests(old)
	now, err2 := l.NonTests(new)
	return was == now, errors.Join(err1, err2)
}
