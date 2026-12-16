package golang

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The files a build compiles are the GoFiles and CgoFiles of the listed
// packages in the module's tree, nested modules too, relative to the
// module's dir (#1389). The standard library, the module cache, test
// variants and files no build compiles are not.
func TestBuiltFiles(t *testing.T) {
	stdout := []byte(`{"ImportPath": "path", "Dir": "/goroot/src/path", "Standard": true, "GoFiles": ["path.go"]}
{"ImportPath": "example.com/dep", "Dir": "/gopath/pkg/mod/example.com/dep@v1", "Module": {"Dir": "/gopath/pkg/mod/example.com/dep@v1"}, "GoFiles": ["dep.go"]}
{"ImportPath": "example.com/tools/util", "Dir": "/m/tools/util", "Module": {"Dir": "/m/tools"}, "GoFiles": ["util.go"]}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "CgoFiles": ["c.go"], "IgnoredGoFiles": ["gen.go", "x_windows.go"], "TestGoFiles": ["calc_test.go"]}
{"ImportPath": "example.com/calc [example.com/calc.test]", "ForTest": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "GoFiles": ["calc.go", "export_test.go"]}
{"ImportPath": "example.com/calc/none", "Dir": "/m/none", "Module": {"Dir": "/m"}, "Match": ["./..."], "Error": {"Err": "build constraints exclude all Go files"}}
`)
	b, ok := any(Go{}).(lang.BuiltFileser)
	if !ok {
		t.Fatal("Go is no BuiltFileser")
	}

	got, err := b.BuiltFiles(stdout)

	if want := map[string]bool{"calc.go": true, "c.go": true, "tools/util/util.go": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
	if _, err := b.BuiltFiles([]byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("a cut stream: no error")
	}
}
