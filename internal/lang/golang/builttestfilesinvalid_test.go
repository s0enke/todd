package golang

import (
	"testing"
)

// A file whose header go/build can't parse (InvalidGoFiles) fails its
// package's test build, so it counts as built (#1410): an edit that makes
// one is judged, as it breaks the tests.
func TestBuiltTestFilesInvalid(t *testing.T) {
	stdout := []byte(`{"ImportPath": "example.com/calc", "Dir": "/m", "Module": {"Dir": "/m"}, "Match": ["./..."], "GoFiles": ["calc.go"], "InvalidGoFiles": ["broken_test.go"], "TestGoFiles": ["calc_test.go"]}
`)

	got, err := Go{}.BuiltTestFiles(stdout)

	if err != nil || !got["broken_test.go"] {
		t.Errorf("BuiltTestFiles = %v, %v; want broken_test.go in it", got, err)
	}
}
