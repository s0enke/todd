package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// An embed pattern of a test file that matches no file is an error of the
// test's build, on neither the package's own entry nor another package's:
// the reach of that package is unknown, in either test package, and the
// reach of the others known (#1913).
func TestListReachOfAPackageWithABrokenEmbedInItsTestsIsUnknown(t *testing.T) {
	t.Parallel()
	const calc = "package calc\n\nimport (\n\t_ \"example.com/calc/ex\"\n\t_ \"example.com/calc/in\"\n)\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":  calc,
		"in/in.go":      "package in\n",
		"in/in_test.go": "package in\n\nimport _ \"embed\"\n\n//go:embed gen.txt\nvar gen string\n",
		"ex/ex.go":      "package ex\n",
		"ex/ex_test.go": "package ex_test\n\nimport _ \"embed\"\n\n//go:embed gen.txt\nvar gen string\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", calc, []string{"calc", "in", "ex"})

	if len(reach["calc"]) != 3 || reach["in"] != nil || reach["ex"] != nil {
		t.Errorf("reach %#v, want calc's three packages, and in's and ex's unknown", reach)
	}
}
