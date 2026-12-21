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

// A package of a nested module in the tree, required through a replace, is
// in the reach of the tests that link it, by its dir in the tree (#1389):
// a change there is a change of their production.
func TestListReachHoldsANestedModulesPackage(t *testing.T) {
	t.Parallel()
	dir := fixture.Committed(t, map[string]string{
		"go.mod":             "module example.com/calc\n\ngo 1.24\n\nrequire example.com/tools v0.0.0\n\nreplace example.com/tools => ./tools\n",
		"calc/calc.go":       "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":  "package calc\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/tools/util\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"tools/go.mod":       "module example.com/tools\n\ngo 1.24\n",
		"tools/util/util.go": "package util\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", "package calc\n\nfunc Add(a, b int) int { return a + b }\n", []string{"calc"})

	if want := map[string]bool{"calc": true, "tools/util": true}; !maps.Equal(reach["calc"], want) {
		t.Errorf("reach %v, want calc reaching %v", reach, want)
	}
}
