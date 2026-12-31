package cached

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// unbuilt is a run of code that does not build.
type unbuilt struct{}

func (unbuilt) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	return testrun.MapA{Problem: "no map", Cause: "compile-error"}
}

// The answer to a run with a problem has the cause of the run's (#2044).
func TestMapsHandsOnTheCause(t *testing.T) {
	m := Maps{
		Inner: unbuilt{},
		Scan:  func(testrun.MapQ) (Scanned, string) { return Scanned{Now: covermap.Tree{}}, "" },
		Log:   func(string, ...any) {},
	}

	a := m.Map(testrun.MapQ{Root: "/root", All: true})

	if a.Problem != "no map" || a.Cause != "compile-error" {
		t.Errorf("got %+v, want the run's problem and cause", a)
	}
}
