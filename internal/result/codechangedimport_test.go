package result

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// sources is toy that reports the first line of a file, a source of another
// file, as its import and leaves it out of the skeleton.
type sources struct{ toy.Toy }

func (sources) Shape(src []byte) (lang.Shape, error) {
	imports, code, _ := strings.Cut(string(src), "\n")
	s, err := toy.Toy{}.Shape([]byte(code))
	s.Imports = imports
	return s, err
}

// With another import each test of the file counts as changed, also one that
// does not use it: the comparison is strict, so it needs no bindings (#2232).
func TestCodeChangedTestsWithAnotherImport(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache on macOS
	root, _ := toyProject(t)
	swapped := strings.Replace(toyTest, "./calc.toy", "./other.toy", 1)

	got := CodeChangedTests(git.Adapter{}, sources{}, root, cycle.Rev("HEAD"), map[string]string{"calc_test.toy": swapped})

	if want := map[string][]string{"calc_test.toy": {"test_add"}}; !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("got %v, want %v", got, want)
	}
}
