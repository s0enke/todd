package golang

import (
	"maps"
	"testing"
)

// A vendored package's Dir is in the tree, but go list gives its module no
// Dir: its files are no built files of the project (#1389, D3).
func TestBuiltFilesLeaveOutVendoredPackages(t *testing.T) {
	stdout := []byte(`{"ImportPath": "example.com/calc", "Name": "calc", "Dir": "/m", "Module": {"Path": "example.com/calc", "Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"]}
{"ImportPath": "example.com/dep", "Name": "dep", "Dir": "/m/vendor/example.com/dep", "Module": {"Path": "example.com/dep", "Version": "v1.0.0", "GoVersion": "1.24"}, "DepOnly": true, "GoFiles": ["dep.go"]}
`)

	got, err := Go{}.BuiltFiles(stdout)

	if want := map[string]bool{"calc.go": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
}
