package parsing

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/php"
)

// A PHP adapter keeps its vendor folder (#287), its runs of only some
// tests and its runs of other packages' tests (#477) through Wrap.
func TestWrapKeepsPHPKinds(t *testing.T) {
	l := Wrap(php.PHP{}, t.TempDir(), nil)

	_, vendored := l.(lang.Vendored)
	_, mutator := l.(lang.TestsMutator)
	_, cross := l.(lang.CrossTester)
	if !vendored || !mutator || !cross {
		t.Errorf("vendored %v, tests mutator %v, cross tester %v; want all", vendored, mutator, cross)
	}
}
