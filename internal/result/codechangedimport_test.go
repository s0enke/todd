package result

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// With another import each test of the file counts as changed, also one that
// does not use it: the comparison is strict, so it needs no bindings (#2232).
func TestCodeChangedTestsWithAnotherImport(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // the user cache on macOS
	root, _ := toyProject(t)
	swapped := strings.Replace(toyTest, "./calc.toy", "./other.toy", 1)

	got := CodeChangedTests(git.Adapter{}, toy.Toy{}, root, cycle.Rev("HEAD"), map[string]string{"calc_test.toy": swapped})

	if !slices.Equal(got["calc_test.toy"], []string{"test_add"}) {
		t.Errorf("got %v, want test_add of calc_test.toy", got)
	}
}
