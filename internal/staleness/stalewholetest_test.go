package staleness

import (
	"maps"
	"slices"
	"testing"
)

// A changed test the map has a unit of does not also run by name when its
// package runs whole (#2032): the whole run holds it, and counts alone.
func TestStaleWholePackageHoldsItsChangedTest(t *testing.T) {
	now := keptOfCalc().Tree
	now.Files["calc_test.go"] = "t2"
	now.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
	now.Files["README"] = "r2" // no test file: package calc runs whole

	stale, by, all := StaleWith(keptOfCalc(), now, "", nil, nil)

	var got []string
	for _, u := range stale {
		got = append(got, u.Package+":"+u.Test)
	}
	if all || !slices.Equal(got, []string{"calc:"}) || !maps.Equal(by, map[string]int{"whole_pkgs": 1}) {
		t.Errorf("stale %v by %v (all: %v), want [calc:] by map[whole_pkgs:1]", got, by, all)
	}
}
