package toy

import (
	"maps"
	"testing"
)

// The listing names one test file per line (#1410): a path with a space
// is one file.
func TestBuiltTestFilesWithASpace(t *testing.T) {
	got, err := Toy{}.BuiltTestFiles([]byte("a b_test.toy\ncalc_test.toy\n"))

	if want := map[string]bool{"a b_test.toy": true, "calc_test.toy": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltTestFiles = %v, %v; want %v", got, err, want)
	}
}
