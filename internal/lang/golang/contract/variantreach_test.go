package contract

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A nested module's package that imports the package under test is listed
// only as its build for that test, if the package has tests of its own
// package too: what it embeds is not known by its name, so the reach of the
// package whose external tests import it is unknown, and no other's (#1913).
func TestListReachOfAPackageListedOnlyForItsTestIsUnknown(t *testing.T) {
	t.Parallel()
	const calc = "package calc\n"
	dir := fixture.Committed(t, map[string]string{
		"go.mod":               "module example.com/calc\n\ngo 1.24\n\nrequire example.com/tools v0.0.0\n\nreplace example.com/tools => ./tools\n",
		"calc/calc.go":         calc,
		"calc/calc_test.go":    "package calc\n",
		"calc/ex_test.go":      "package calc_test\n\nimport _ \"example.com/tools/h\"\n",
		"util/util.go":         "package util\n",
		"tools/go.mod":         "module example.com/tools\n\ngo 1.24\n\nrequire example.com/calc v0.0.0\n",
		"tools/h/h.go":         "package h\n\nimport (\n\t_ \"embed\"\n\n\t_ \"example.com/calc/calc\"\n)\n\n//go:embed prog/main.go\nvar src string\n",
		"tools/h/prog/main.go": "package main\n\nfunc main() {}\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	reach := mutation.ListReachBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", calc, []string{"calc", "util"})

	if reach["calc"] != nil || !reach["util"]["util"] {
		t.Errorf("reach %#v, want calc's unknown and util's known", reach)
	}
}
