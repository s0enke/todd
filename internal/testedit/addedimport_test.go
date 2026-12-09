package testedit_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// An import the edit adds for one test names only that test, not every test
// of the package (#1158).
func TestEditedTestsAddedImport(t *testing.T) {
	root := t.TempDir()
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestSub(t *testing.T) {}\n"
	for name, content := range map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc_test.go": old,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	content := "package calc\n\nimport (\n\t\"strings\"\n\t\"testing\"\n)\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestSub(t *testing.T) { _ = strings.ToUpper(\"\") }\n"
	cov := lang.CoverageMap{Packages: map[string]string{"calc": "."}, Units: []lang.Unit{{Package: "calc", Test: "TestAdd"}, {Package: "calc", Test: "TestSub"}}}

	pkg, tests := testedit.EditedTests(cov, "calc_test.go", root, golang.Go{}, content)

	if pkg != "calc" || !slices.Equal(tests, []string{"TestSub"}) {
		t.Errorf("got %q %v; want calc [TestSub]", pkg, tests)
	}
}
