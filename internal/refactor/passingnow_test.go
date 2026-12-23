package refactor

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// Pass two after a removal runs the tests that pass on the tree after the
// edit: a broken test fails on every mutant (#1028). The map comes from the
// port: no tool runs here.
func TestPassingNowKeepsOnlyThePassingUnits(t *testing.T) {
	after := map[string]string{"calc.toy": "edited\n"}
	maps := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{
		{Package: ".", Test: "test_add"},
		{Package: ".", Test: "test_sub", Failed: true},
		{Package: ".", Test: "test_mul"},
	}}}}

	now := passingNow(maps, "/root", after)

	if !slices.EqualFunc(now.Units, []string{"test_add", "test_mul"}, func(u lang.Unit, name string) bool { return u.Test == name }) {
		t.Errorf("units %v, want test_add and test_mul", now.Units)
	}
	if want := []testrun.MapQ{{Root: "/root", Files: after}}; !reflect.DeepEqual(maps.Asked, want) {
		t.Errorf("asked %+v, want %+v", maps.Asked, want)
	}
}

// Without a map no unit passes: all mutants are left for the last green.
func TestPassingNowWithoutAMapHasNoUnit(t *testing.T) {
	maps := &testruntest.Maps{A: testrun.MapA{Problem: "no map"}}

	if now := passingNow(maps, "/root", nil); len(now.Units) != 0 {
		t.Errorf("units %v, want none", now.Units)
	}
}
