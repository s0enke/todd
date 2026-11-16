package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// A checkpoint of a change to tests only is denied at the first changed
// test file the check denies (Q75): here add_test.go, weakened, though
// sub_test.go after it is a refactor.
func TestCheckTreeDeniesAtFirstDeniedTestFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2m")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := func(name, call, want string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc " + name + "(t *testing.T) {\n\tif " + call + " != " + want + " {\n\t\tt.Fatal(\"want " + want + "\")\n\t}\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":      "module example.com/calc\n\ngo 1.24\n",
		"calc.go":     "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"add_test.go": test("TestAdd", "Add(2, 3)", "5"),
		"sub_test.go": test("TestSub", "Sub(3, 2)", "1"),
	})
	fixture.WriteFile(t, filepath.Join(root, "add_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(2, 3)\n}\n")
	fixture.WriteFile(t, filepath.Join(root, "sub_test.go"), test("TestSub", "Sub(5, 4)", "1"))

	got := CheckTree(golang.Go{}, runner.LoadConfig(), root, "HEAD")

	if got.Verdict != "deny" || got.Cause != "test-weakened" {
		t.Errorf("got %+v, want deny test-weakened", got)
	}
}
