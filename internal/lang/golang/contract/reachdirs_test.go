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

// The reach is the module dirs a package's tests link, as go list lists
// them on the tree with the edit (#1389): a package the edit itself
// creates is in it, by its dir, and the standard library is not.
func TestListReachHoldsAPackageTheEditCreates(t *testing.T) {
	t.Parallel()
	dir := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go": "package calc\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/calc/lib/util\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "lib/util/util.go", "package util\n", []string{"calc"})

	if want := map[string]bool{"calc": true, "lib/util": true}; !maps.Equal(reach["calc"], want) {
		t.Errorf("reach %v, want calc reaching %v", reach, want)
	}
}
