package check

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit while the tests are red that leaves them red is
// allowed as red: no mutant runs.
func TestProdEditRedToRedAllowed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n",
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn b + a\n}\n")

	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %+v, want allow red", got)
	}
}
