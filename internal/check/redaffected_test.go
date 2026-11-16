package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A production edit on a tree that was not green runs the affected tests
// after it even when the dirty tests do not build (#222, Q67): a test the
// edit breaks in another package is seen. HEAD does not build, so there is
// no map of it and every test is affected, here TestOther, which leaves a
// marker file when it runs.
func TestCheckRedRunsAffectedTestsWhenNotGreenBefore(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "package calc\n\nfunc Add(a, b int) int { return a + b }\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc.go":             add,
		"calc_test.go":        "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tvar s string = Add(2, 3)\n\t_ = s\n}\n",
		"other/other_test.go": "package other\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestOther(t *testing.T) {\n\tif err := os.WriteFile(os.Getenv(\"TODD_MARK\"), nil, 0o644); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
	})
	mark := filepath.Join(t.TempDir(), "other-ran")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_MARK=" + mark})

	checkRed(golang.Go{}, c, root, "calc.go", add+"\nfunc Sub(a, b int) int { return a - b }\n", judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[[2]string]bool{}})

	if _, err := os.Stat(mark); err != nil {
		t.Errorf("TestOther did not run (%v), want every test after a failed build without a map of HEAD", err)
	}
}
