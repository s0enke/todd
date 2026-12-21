package contract

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A vendored package's files are no built files of the project (#1389,
// D3): go list says they come from a module outside the tree, so they stay
// in the key whatever the reach.
func TestListReachBuiltLeavesOutVendoredFiles(t *testing.T) {
	t.Parallel()
	dir := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n\nrequire example.com/dep v1.0.0\n",
		"vendor/modules.txt":            "# example.com/dep v1.0.0\n## explicit; go 1.24\nexample.com/dep\n",
		"vendor/example.com/dep/dep.go": "package dep\n",
		"calc/calc.go":                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":             "package calc\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/dep\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS=-mod=vendor"})

	reach, built := mutation.ListReachBuiltBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", "package calc\n\nfunc Add(a, b int) int { return a + b }\n", []string{"calc"})

	if reach == nil {
		t.Fatal("no reach: the listing failed")
	}
	if want := map[string]bool{"calc/calc.go": true}; !maps.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
	}
}
