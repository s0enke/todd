package toy

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A build-failed record fails its package as a whole, as Go marks a
// package that does not build (#769): (dir, "") false, and the file it
// names is no unit.
func TestUnitResultsFailsAPackageThatDoesNotBuild(t *testing.T) {
	got := Toy{}.UnitResults([]byte("pass test_add\npackage geo\nbuild-failed geo/geo.toy\n"))

	want := map[lang.UnitID]bool{{".", "test_add"}: true, {"geo", ""}: false}
	if !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
