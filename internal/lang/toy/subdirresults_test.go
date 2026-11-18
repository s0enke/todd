package toy

import (
	"maps"
	"testing"
)

// A test's record after a "package <dir>" record is a unit of that package
// (#769); the package record itself is no unit.
func TestUnitResultsTakesEachTestsPackage(t *testing.T) {
	got := Toy{}.UnitResults([]byte("pass test_add\npackage geo\nfail test_area\npackage e2e\n"))

	want := map[[2]string]bool{{".", "test_add"}: true, {"geo", "test_area"}: false}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
