package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Removing the only test of another package's code from a package with
// production code is judged by the mutants of what it ran there (#484):
// TestDouble alone detects other.Double's, so its removal loses them.
func TestRemovedTestOfAnotherPackagesCodeIsJudged(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "package calc\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc/other\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":         "module example.com/calc\n\ngo 1.24\n",
		"calc.go":        "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go":   add + "\nfunc TestDouble(t *testing.T) {\n\tif other.Double(2) != 4 {\n\t\tt.Fatal(\"want 4\")\n\t}\n}\n",
		"other/other.go": "package other\n\nfunc Double(a int) int {\n\treturn a + a\n}\n",
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n")

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
