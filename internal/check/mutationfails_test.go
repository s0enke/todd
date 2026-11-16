package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit from red to green whose mutation run fails is denied
// as a todd error, never judged without its mutants: here the run cannot
// finish within TODD_MUTATION_TIMEOUT.
func TestProdEditMutationRunFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_MUTATION_TIMEOUT", "1ms")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn 0\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})

	got := Check(golang.Go{}, runner.LoadConfig(), root, "calc.go", "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "TODD_MUTATION_TIMEOUT") {
		t.Errorf("got %+v, want deny todd-error naming TODD_MUTATION_TIMEOUT", got)
	}
}
