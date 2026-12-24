package golang

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// Go names a test file's package from one go list of the files' dirs
// (#1921), each dir once. The import path is that of the package its dir
// matched, also where no file is built. go list gives a dir it can't place
// no module: its package is not known.
func TestTestFilePackages(t *testing.T) {
	p, ok := any(Go{}).(lang.TestFilePackager)
	if !ok {
		t.Fatal("Go is no lang.TestFilePackager")
	}
	files := []string{"calc_test.go", "geo/a_test.go", "geo/b_test.go", "only/only_test.go", "outside/o_test.go"}

	argv := p.TestFilePackagesCommand(files)

	if want := []string{"go", "list", "-e", "-find", "-json=ImportPath,Match,Module", ".", "./geo", "./only", "./outside"}; !slices.Equal(argv, want) {
		t.Errorf("command %q, want %q", argv, want)
	}
	got, err := p.ParseTestFilePackages(files, []byte(`{"ImportPath": "example.com/calc", "Module": {"Dir": "/m"}, "Match": ["."]}
{"ImportPath": "example.com/calc/geo", "Module": {"Dir": "/m"}, "Match": ["./geo"]}
{"ImportPath": "example.com/calc/only", "Module": {"Dir": "/m"}, "Match": ["./only"], "Error": {"Err": "build constraints exclude all Go files in /m/only"}}
{"ImportPath": "./outside", "Match": ["./outside"], "Error": {"Err": "main module (example.com/calc) does not contain package example.com/calc/outside"}}
`))
	want := map[string]string{
		"calc_test.go":      "example.com/calc",
		"geo/a_test.go":     "example.com/calc/geo",
		"geo/b_test.go":     "example.com/calc/geo",
		"only/only_test.go": "example.com/calc/only",
	}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("packages %v, %v; want %v", got, err, want)
	}
	if _, err := p.ParseTestFilePackages(files, []byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("a cut stream: no error")
	}
}
