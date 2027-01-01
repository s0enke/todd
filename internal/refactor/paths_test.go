package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/before"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
)

// packageTests names the tests of the package's test files: a dir named
// like one is no test file, nor is a file of another kind with a test in
// it, and a package dir that can't be listed, here as it is a file, is a
// problem.
func TestPackageTests(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTests, "data_test.toy/README": "fixtures\n", "NOTES": "test_notes() {\n\t:\n}\n"})

	names, problem := before.PackageTests(toy.Toy{}, root, ".")

	if slices.Sort(names); problem != "" || !slices.Equal(names, []string{"test_add", "test_sub"}) {
		t.Errorf("names %v, problem %q; want test_add and test_sub", names, problem)
	}
	if _, problem := before.PackageTests(toy.Toy{}, root, "NOTES"); problem == "" {
		t.Error("a package dir that is a file: want a problem")
	}
}
