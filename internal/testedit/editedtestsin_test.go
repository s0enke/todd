package testedit

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The helpers that name a changed variable are searched in the test files
// that files gives for the edited file's dir (#1864): their lines are the
// map's there, while the helper on disk moved down.
func TestEditedTestsInSearchesTheGivenFiles(t *testing.T) {
	t.Parallel()
	const check = "check() {\n\t[ \"$1\" = \"$want\" ]\n}\n"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "e2e", "check_test.toy"), "# a\n# b\n# c\n# d\n"+check)
	cov := lang.CoverageMap{Packages: map[string]string{"e2e": "e2e"}, Units: []lang.Unit{
		{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "e2e/check_test.toy", From: 2, To: 2}}},
		{Package: "e2e", Test: "test_noop"},
	}}
	files := func(dir string) (map[string][]byte, error) {
		if dir != "e2e" {
			t.Errorf("files of dir %q, want e2e", dir)
		}
		return map[string][]byte{"e2e/check_test.toy": []byte(check)}, nil
	}

	pkg, tests := EditedTestsIn(cov, "e2e/want_test.toy", toy.Toy{}, []byte("want=5\n"), "want=6\n", files)

	if pkg != "e2e" || !slices.Equal(tests, []string{"test_add"}) {
		t.Errorf("got %s %q, want e2e and only test_add", pkg, tests)
	}
}

// If files can't give a test file's source, which tests a changed variable
// reaches is unknown: all of the package's (nil), not none (#1864).
func TestEditedTestsInTakesAllTestsWithoutTheFiles(t *testing.T) {
	t.Parallel()
	cov := lang.CoverageMap{Packages: map[string]string{"calc": "."}}
	files := func(string) (map[string][]byte, error) { return nil, errors.New("no content") }

	pkg, tests := EditedTestsIn(cov, "want_test.toy", toy.Toy{}, []byte("want=5\n"), "want=6\n", files)

	if pkg != "calc" || tests != nil {
		t.Errorf("got %s %q, want calc and nil", pkg, tests)
	}
}
