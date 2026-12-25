package refactor

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A changed test file whose content the last green's record lacks is passed
// over (#1894), and the changed test files after it are still read (#1417).
func TestOtherEditsSinceReadsPastAFileWithoutContent(t *testing.T) {
	root := t.TempDir()
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), "test_a() {\n\t:\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), "test_b() {\n\t:\n}\n")
	since := filesThen{"a_test.toy": noContent, "b_test.toy": []byte("test_b() {\n\tfalse\n}\n")}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}}

	got := otherEditsSince(git.Adapter{}, toy.Toy{}, root, "edited_test.toy", since, cov)

	if want := []editedTests{{pkg: ".", tests: []string{"test_b"}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}
