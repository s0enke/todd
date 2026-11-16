package toy

import "testing"

// The coverage map's run of a tree that does not build is an error, as
// Go's: there is no map of it.
func TestParseUnitsBuildFailed(t *testing.T) {
	if _, err := (Toy{}).ParseUnits([]byte("ran calc.toy 3\nbuild-failed calc_test.toy\n")); err == nil {
		t.Error("no error, want one")
	}
}
