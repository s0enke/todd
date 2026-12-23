package refactor

import (
	"reflect"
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
	packages := map[string]string{".": "."}
	add, sub, mul := lang.Unit{Package: ".", Test: "test_add"}, lang.Unit{Package: ".", Test: "test_sub", Failed: true}, lang.Unit{Package: ".", Test: "test_mul"}
	maps := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{Packages: packages, Units: []lang.Unit{add, sub, mul}}}}

	now := passingNow(maps, "/root", after)

	if want := (lang.CoverageMap{Packages: packages, Units: []lang.Unit{add, mul}}); !reflect.DeepEqual(now, want) {
		t.Errorf("map %+v, want %+v", now, want)
	}
	if want := []testrun.MapQ{{Root: "/root", Files: after}}; !reflect.DeepEqual(maps.Asked, want) {
		t.Errorf("asked %+v, want %+v", maps.Asked, want)
	}
}
