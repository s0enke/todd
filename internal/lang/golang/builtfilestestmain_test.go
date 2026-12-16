package golang

import (
	"maps"
	"testing"
)

// The test main go list makes of a package's tests (ImportPath p.test,
// Name main, GoFiles _testmain.go) is no file on disk: none of its files
// are built ones (#1389, roborev 1000).
func TestBuiltFilesLeaveOutTheTestMain(t *testing.T) {
	stdout := []byte(`{"ImportPath": "example.com/calc", "Name": "calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"]}
{"ImportPath": "example.com/calc.test", "Name": "main", "Dir": "/m", "Module": {"Dir": "/m"}, "GoFiles": ["_testmain.go"]}
`)

	got, err := Go{}.BuiltFiles(stdout)

	if want := map[string]bool{"calc.go": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltFiles = %v, %v; want %v", got, err, want)
	}
}
