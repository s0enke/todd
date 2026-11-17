package parsing

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// vendoredParser is toy as PHP is to Wrap: a lang.Parser with a vendor
// folder, mutation runs of only some tests and of other packages' tests.
type vendoredParser struct{ toy.Toy }

func (vendoredParser) ParseCommand() []string { return []string{"true"} }

func (vendoredParser) ParseSources([]byte) (map[string]lang.Parsed, error) { return nil, nil }

func (vendoredParser) Vendor() (dir, lock string) { return "vendor", "deps.lock" }

func (vendoredParser) MutationRuns(dir, path string) bool { return false }

// A vendored parser, as the PHP adapter is, keeps its vendor folder (#287),
// its runs of only some tests and its runs of other packages' tests (#477)
// through Wrap.
func TestWrapKeepsPHPKinds(t *testing.T) {
	l := Wrap(vendoredParser{}, t.TempDir(), nil)

	_, vendored := l.(lang.Vendored)
	_, mutator := l.(lang.TestsMutator)
	_, cross := l.(lang.CrossTester)
	if !vendored || !mutator || !cross {
		t.Errorf("vendored %v, tests mutator %v, cross tester %v; want all", vendored, mutator, cross)
	}
}
