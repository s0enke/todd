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

// go list names the package of a test file with no test run (#1921): of a
// built one, of an in-package and an external one that a build constraint
// excludes beside it, and of the only file of its dir, excluded too. A dir
// of another module has no package known here, and with a broken go.mod the
// command fails, so none is known. The catalogue rows cannot hold the
// only-file case: Go's coverage map has no such dir.
func TestTestFilePackagesOfBuiltAndExcludedFiles(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"go.mod":               "module example.com/calc\n\ngo 1.24\n",
		"root_test.go":         "package calc\n",
		"geo/geo_test.go":      "package geo\n",
		"geo/ignored_test.go":  "//go:build never\n\npackage geo\n",
		"geo/external_test.go": "//go:build never\n\npackage geo_test\n",
		"only/only_test.go":    "//go:build never\n\npackage only\n",
		"nested/go.mod":        "module example.com/nested\n\ngo 1.24\n",
		"nested/n_test.go":     "package nested\n",
	}
	dir := t.TempDir()
	fixture.WriteFiles(t, dir, files)
	tests := slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(f string) bool { return filepath.Base(f) == "go.mod" })
	g := golang.Go{}
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "GOFLAGS="})

	stdout, exit, _, err := c.Run(dir, c.TestTimeout, g.TestFilePackagesCommand(tests))
	if err != nil || exit != 0 {
		t.Fatalf("listing: exit %d, %v", exit, err)
	}
	got, err := g.ParseTestFilePackages(tests, stdout)

	want := map[string]string{
		"root_test.go":         "example.com/calc",
		"geo/geo_test.go":      "example.com/calc/geo",
		"geo/ignored_test.go":  "example.com/calc/geo",
		"geo/external_test.go": "example.com/calc/geo",
		"only/only_test.go":    "example.com/calc/only",
	}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("packages %v, %v; want %v", got, err, want)
	}

	fixture.WriteFile(t, filepath.Join(dir, "go.mod"), "no module\n")
	if stdout, exit, _, err := c.Run(dir, c.TestTimeout, g.TestFilePackagesCommand(tests)); err == nil && exit == 0 {
		t.Errorf("a broken go.mod: %s; want a failed command", stdout)
	}
}
