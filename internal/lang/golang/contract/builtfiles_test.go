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

// The built files are the Go files a build of the listed packages compiles
// (#1389), a nested module's package the tests import too. Files no build
// compiles stay out, and so in the key: testdata, a build-ignored file, an
// other GOOS's file, a dir whose files are all ignored, and a nested
// module's package no test imports.
func TestListReachBuiltListsTheCompiledFiles(t *testing.T) {
	t.Parallel()
	dir := fixture.Committed(t, map[string]string{
		"go.mod":               "module example.com/calc\n\ngo 1.24\n\nrequire example.com/tools v0.0.0\n\nreplace example.com/tools => ./tools\n",
		"calc/calc.go":         "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":    "package calc\n\nimport (\n\t\"testing\"\n\n\t_ \"example.com/tools/util\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
		"calc/gen.go":          "//go:build ignore\n\npackage main\n",
		"calc/x_plan9.go":      "package calc\n",
		"calc/testdata/x.go":   "package x\n",
		"none/none.go":         "//go:build ignore\n\npackage none\n",
		"tools/go.mod":         "module example.com/tools\n\ngo 1.24\n",
		"tools/util/util.go":   "package util\n",
		"tools/other/other.go": "package other\n",
	})
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	_, built := mutation.ListReachBuiltBy(git.Adapter{}, golang.Go{}, c, dir, "calc/calc.go", "package calc\n\nfunc Add(a, b int) int { return a + b }\n", []string{"calc"})

	if want := map[string]bool{"calc/calc.go": true, "tools/util/util.go": true}; !maps.Equal(built, want) {
		t.Errorf("built %v, want %v", built, want)
	}
}
