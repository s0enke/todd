package testedit_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// #1158's sequence against the last green's file (#1186): TestAdd changed
// in an amber step that left an import unused, then the edit removing it.
// The targets are the code TestAdd ran (calc), not the code of every test
// of the package (TestNeg ran neg).
func TestRanTargetsFromImportRemoval(t *testing.T) {
	root := t.TempDir()
	const last = "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/neg\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestNeg(t *testing.T) {\n\tif neg.Neg(2) != -2 {\n\t\tt.Fatal(\"want -2\")\n\t}\n}\n"
	changed := strings.Replace(last, "Add(2, 3) != 5", "Add(1, 1) != 2", 1)
	broken := strings.Replace(changed, "import (\n", "import (\n\t\"strings\"\n", 1)
	for name, content := range map[string]string{
		"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"neg/neg.go":   "package neg\n\nfunc Neg(a int) int { return -a }\n",
		"calc_test.go": broken,
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cov := lang.CoverageMap{Packages: map[string]string{"calc": "."}, Units: []lang.Unit{
		{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 3}}},
		{Package: "calc", Test: "TestNeg", Ran: []lang.Block{{File: filepath.Join("neg", "neg.go"), From: 3, To: 3}}},
	}}

	targets, _ := testedit.RanTargetsFrom(golang.Go{}, root, cov, "calc_test.go", []byte(last), changed)

	if dirs := slices.Sorted(maps.Keys(targets)); !slices.Equal(dirs, []string{"."}) {
		t.Errorf("targets in %v; want only calc's dir", dirs)
	}
}
