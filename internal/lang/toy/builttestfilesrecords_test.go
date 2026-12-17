package toy

import (
	"maps"
	"testing"
)

// The listing's other records (#1409), a kind and paths split by tabs,
// name no test file.
func TestBuiltTestFilesSkipsOtherRecords(t *testing.T) {
	got, err := Toy{}.BuiltTestFiles([]byte("built\tcalc.toy\nsources\tcalc_test.toy\tcalc.toy\ncalc_test.toy\n"))

	if want := map[string]bool{"calc_test.toy": true}; err != nil || !maps.Equal(got, want) {
		t.Errorf("BuiltTestFiles = %v, %v; want %v", got, err, want)
	}
}
