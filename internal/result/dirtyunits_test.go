package result

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// The dirty units pair each dirty test with its file's package (#1207): a
// test named alike in two dirs is two units, and a file in a dir the map
// does not know names its tests with no package. A package can map to the
// file itself, as a PHP test class does.
func TestDirtyUnits(t *testing.T) {
	root, _ := toyProject(t)
	files := map[string]string{
		"same_test.toy":      "test_same() {\n\t:\n}\n",
		"sub/same_test.toy":  "test_same() {\n\t:\n}\n",
		"new/new_test.toy":   "test_new() {\n\t:\n}\n",
		"cls/class_test.toy": "test_class() {\n\t:\n}\n",
	}
	m := lang.CoverageMap{Packages: map[string]string{".": ".", "sub": "sub", "Class": "cls/class_test.toy"}}

	got := DirtyUnits(toddignore.VCS, toy.Toy{}, root, cycle.Rev("HEAD"), files, m)

	want := []lang.UnitID{{"", "test_new"}, {".", "test_same"}, {"Class", "test_class"}, {"sub", "test_same"}}
	if slices.SortFunc(got, func(a, b lang.UnitID) int { return slices.Compare(a[:], b[:]) }); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
