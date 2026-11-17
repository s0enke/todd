package testedit

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The edited file's package is the one of its dir (Go, toy), or one that maps to
// the file itself (a PHP class).
func TestEditedTestsPackageOfFile(t *testing.T) {
	t.Parallel()
	cov := lang.CoverageMap{Packages: map[string]string{
		"example.com/calc":     ".",
		"example.com/calc/sub": "sub",
		"Calc\\AddTest":        "tests/AddTest.php",
	}}
	for file, want := range map[string]string{"calc_test.toy": "example.com/calc", "tests/AddTest.php": "Calc\\AddTest"} {
		pkg, _ := EditedTests(cov, file, t.TempDir(), toy.Toy{}, "")

		if pkg != want {
			t.Errorf("%s: package %q, want %q", file, pkg, want)
		}
	}
}
