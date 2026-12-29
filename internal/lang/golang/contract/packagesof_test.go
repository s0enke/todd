package contract

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// packagesOf is PackagesOf of every Go file of a project, on a real listing.
func packagesOf(t *testing.T, files map[string]string, env ...string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, files)
	goFiles := slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(f string) bool { return filepath.Ext(f) != ".go" })
	g := golang.Go{}
	c := runner.ConfigFrom(append([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="}, env...))
	stdout, exit, _, err := c.Run(dir, c.TestTimeout, g.DepsCommand())
	if err != nil || exit != 0 {
		t.Fatalf("listing: exit %d, %v", exit, err)
	}
	got, err := g.PackagesOf(stdout, goFiles)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// go list tells which files the tests can run, and their package (#2201): a
// compiled one, one with a broken header, the files of a package with only
// tests, one that a build tag excludes and a compiled package embeds, and
// one below testdata that only a test imports. An excluded file, a nested
// module that nothing uses and other testdata are absent.
func TestPackagesOfFilesTheTestsCanRun(t *testing.T) {
	t.Parallel()

	got := packagesOf(t, map[string]string{
		"go.mod":                "module example.com/calc\n\ngo 1.24\n",
		"calc.go":               "package calc\n",
		"rule.go":               "//go:build never\n\npackage calc\n",
		"all/excluded.go":       "//go:build never\n\npackage all\n",
		"broken/ok.go":          "package broken\n",
		"broken/broken.go":      "",
		"alone/alone.go":        "",
		"only/only_test.go":     "package only\n",
		"only/external_test.go": "package only_test\n\nimport _ \"example.com/calc/testdata/helper\"\n",
		"emb/emb.go":            "package emb\n\nimport _ \"embed\"\n\n//go:embed prog.go\nvar src string\n",
		"emb/prog.go":           "//go:build ignore\n\npackage main\n",
		"testdata/helper/h.go":  "package helper\n",
		"testdata/other/o.go":   "package other\n\nfunc broken( {\n",
		"nested/go.mod":         "module example.com/nested\n\ngo 1.24\n",
		"nested/n.go":           "package nested\n",
	})

	want := map[string]string{
		"calc.go":               "example.com/calc",
		"broken/ok.go":          "example.com/calc/broken",
		"broken/broken.go":      "example.com/calc/broken",
		"alone/alone.go":        "example.com/calc/alone",
		"only/only_test.go":     "example.com/calc/only",
		"only/external_test.go": "example.com/calc/only",
		"emb/emb.go":            "example.com/calc/emb",
		"emb/prog.go":           "example.com/calc/emb",
		"testdata/helper/h.go":  "example.com/calc/testdata/helper",
	}
	if !maps.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
}

// In a workspace, ./... of the root matches the root's own module only
// (#2201): a nested module of the workspace is present if a package of the
// root imports it, and absent if none does. The tests of the root do not run
// those of the imported one, so its test file is absent.
func TestPackagesOfAWorkspace(t *testing.T) {
	t.Parallel()

	got := packagesOf(t, map[string]string{
		"go.work":        "go 1.24\n\nuse (\n\t.\n\t./used\n\t./apart\n)\n",
		"go.mod":         "module example.com/calc\n\ngo 1.24\n",
		"calc.go":        "package calc\n\nimport _ \"example.com/used\"\n",
		"used/go.mod":    "module example.com/used\n\ngo 1.24\n",
		"used/u.go":      "package used\n",
		"used/u_test.go": "package used\n",
		"apart/go.mod":   "module example.com/apart\n\ngo 1.24\n",
		"apart/a.go":     "package apart\n",
	})

	want := map[string]string{"calc.go": "example.com/calc", "used/u.go": "example.com/used"}
	if !maps.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
}

// A package that go list has only as its build for a test keeps its own
// name (#2201): the helper below testdata imports the package under test,
// and only the external test of that package imports the helper.
func TestPackagesOfAPackageBuiltOnlyForATest(t *testing.T) {
	t.Parallel()

	got := packagesOf(t, map[string]string{
		"go.mod":               "module example.com/calc\n\ngo 1.24\n",
		"calc.go":              "package calc\n",
		"in_test.go":           "package calc\n",
		"x_test.go":            "package calc_test\n\nimport _ \"example.com/calc/testdata/helper\"\n",
		"testdata/helper/h.go": "package helper\n\nimport _ \"example.com/calc\"\n",
	})

	want := map[string]string{
		"calc.go":              "example.com/calc",
		"in_test.go":           "example.com/calc",
		"x_test.go":            "example.com/calc",
		"testdata/helper/h.go": "example.com/calc/testdata/helper",
	}
	if !maps.Equal(got, want) {
		t.Errorf("packages %v, want %v", got, want)
	}
}

// The files of another module are present if the project's packages import
// it from the tree (#2201): a nested module that go.mod replaces, and a
// vendored one, for which go list has no dir of the module.
func TestPackagesOfModulesInTheTree(t *testing.T) {
	t.Parallel()

	nested := packagesOf(t, map[string]string{
		"go.mod":        "module example.com/calc\n\ngo 1.24\n\nrequire example.com/nested v0.0.0\n\nreplace example.com/nested => ./nested\n",
		"calc.go":       "package calc\n\nimport _ \"example.com/nested\"\n",
		"nested/go.mod": "module example.com/nested\n\ngo 1.24\n",
		"nested/n.go":   "package nested\n",
	})
	if want := map[string]string{"calc.go": "example.com/calc", "nested/n.go": "example.com/nested"}; !maps.Equal(nested, want) {
		t.Errorf("a replaced module: packages %v, want %v", nested, want)
	}

	vendored := packagesOf(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n\nrequire example.com/dep v1.0.0\n",
		"vendor/modules.txt":            "# example.com/dep v1.0.0\n## explicit; go 1.24\nexample.com/dep\n",
		"vendor/example.com/dep/dep.go": "package dep\n",
		"calc.go":                       "package calc\n\nimport _ \"example.com/dep\"\n",
	}, "GOFLAGS=-mod=vendor")
	if want := map[string]string{"calc.go": "example.com/calc", "vendor/example.com/dep/dep.go": "example.com/dep"}; !maps.Equal(vendored, want) {
		t.Errorf("a vendored module: packages %v, want %v", vendored, want)
	}
}
