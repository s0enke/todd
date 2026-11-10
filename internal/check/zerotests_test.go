package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Deleting the last test of a package is a test refactor, judged by its
// mutants, not amber/zero-tests: affected tests that run no test are no
// affected test (#277).
func TestDeletingLastTestOfPackageIsJudged(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"other/other.go":      "package other\n\nfunc Double(a int) int {\n\treturn a + a\n}\n",
		"other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\tif Double(2) != 4 {\n\t\tt.Fatal(\"want 4\")\n\t}\n}\n",
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "other/other_test.go", "package other\n")

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
