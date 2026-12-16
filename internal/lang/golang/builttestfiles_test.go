package golang

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The test files a test build compiles are the TestGoFiles and
// XTestGoFiles of the listed packages in the module's tree, relative to
// the module's dir (#1410). Ignored ones (a build constraint excludes
// them), the module cache's and test variants' are not.
func TestBuiltTestFiles(t *testing.T) {
	stdout := []byte(`{"ImportPath": "example.com/dep", "Dir": "/gopath/pkg/mod/example.com/dep@v1", "Module": {"Dir": "/gopath/pkg/mod/example.com/dep@v1"}, "GoFiles": ["dep.go"], "TestGoFiles": ["dep_test.go"]}
{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "IgnoredGoFiles": ["e2e_test.go"], "TestGoFiles": ["calc_test.go"], "XTestGoFiles": ["example_test.go"]}
{"ImportPath": "example.com/calc/sub", "Dir": "/m/sub", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["sub.go"], "TestGoFiles": ["sub_test.go"]}
{"ImportPath": "example.com/calc [example.com/calc.test]", "ForTest": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "GoFiles": ["calc.go"], "TestGoFiles": ["variant_test.go"]}
`)
	b, ok := any(Go{}).(lang.BuiltTestFileser)
	if !ok {
		t.Fatal("Go is no BuiltTestFileser")
	}

	got, err := b.BuiltTestFiles(stdout)

	if want := map[string]bool{"calc_test.go": true, "example_test.go": true, "sub/sub_test.go": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltTestFiles = %v, %v; want %v", got, err, want)
	}
	if _, err := b.BuiltTestFiles([]byte(`{"ImportPath": "example.com/calc"`)); err == nil {
		t.Error("a cut stream: no error")
	}
}
