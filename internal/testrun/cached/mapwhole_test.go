package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// wholeRun is a run that ran TestAdd whole to its end.
type wholeRun struct{}

func (wholeRun) Units(string, map[string]string, []lang.Unit) testrun.MapA {
	units := []lang.Unit{ran("TestAdd", 1)}
	return testrun.MapA{Map: lang.CoverageMap{Units: units, Packages: packages, Whole: []lang.UnitID{{"p", "TestAdd"}}}, Ran: units}
}

// The answer says which tests its run ran whole to their end (#2060), also
// where the run's map is merged into the kept one.
func TestMapHandsOnTheWholeTestsOfItsRun(t *testing.T) {
	for name, kept := range map[string][]covcache.Cache{
		"full":  nil,
		"stale": {{Tree: was, Map: wasMap}},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := asking(calc(1, "sub", "add2", "old"), wholeRun{}, &mapList{kept: kept})

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}})

			if want := []lang.UnitID{{"p", "TestAdd"}}; !slices.Equal(a.Map.Whole, want) {
				t.Errorf("whole tests %v, want %v", a.Map.Whole, want)
			}
		})
	}
}
