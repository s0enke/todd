package contract

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The built test files are the test files go list says a test build
// compiles (#1410): an internal and an external one. A test file a build
// constraint excludes stays out; one whose header doesn't parse is in, as
// it fails the test build.
func TestBuiltTestFilesListsTheCompiledTestFiles(t *testing.T) {
	t.Parallel()
	dir := fixture.Committed(t, map[string]string{
		"go.mod":              "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":        "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":   "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"calc/x_test.go":      "package calc_test\n",
		"calc/e2e_test.go":    "//go:build e2e\n\npackage calc\n",
		"calc/broken_test.go": "",
	})
	g := golang.Go{}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})
	stdout, exit, _, err := c.Run(dir, c.TestTimeout, g.DepsCommand())
	if err != nil || exit != 0 {
		t.Fatalf("listing: exit %d, %v", exit, err)
	}

	built, err := g.BuiltTestFiles(stdout)

	if want := map[string]bool{"calc/calc_test.go": true, "calc/x_test.go": true, "calc/broken_test.go": true}; err != nil || !maps.Equal(built, want) {
		t.Errorf("built %v, %v; want %v", built, err, want)
	}
}
