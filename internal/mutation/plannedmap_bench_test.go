package mutation

import (
	"fmt"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// BenchmarkPlannedMap is the measurement of #1797: the planned map of 3200
// units in 40 packages, about the size of this repository's map, half of
// them data sets of the other half. With passing given, each data set runs
// by its own name; without, by its top-level test's.
//
//	go test -run '^$' -bench PlannedMap ./internal/mutation
func BenchmarkPlannedMap(b *testing.B) {
	var units []lang.Unit
	var passing []lang.UnitID
	for i := range 1600 {
		for _, set := range []string{"", "/one"} {
			// Each string is made anew, as a decoded map's are.
			pkg := func() string { return fmt.Sprintf("github.com/s0enke/todd/internal/p%02d", i/40) }
			test := func() string { return fmt.Sprintf("TestOfSomeLength%04d%s", i, set) }
			units = append(units, lang.Unit{Package: pkg(), Test: test(), Elapsed: time.Second, CPU: time.Second})
			passing = append(passing, lang.UnitID{pkg(), test()})
		}
	}
	for _, bm := range []struct {
		name    string
		passing []lang.UnitID
	}{{"passing", passing}, {"every", nil}} {
		b.Run(bm.name, func(b *testing.B) {
			s := Selection{f: SelectionFacts{Map: lang.CoverageMap{Units: units}, Passing: bm.passing}}
			for b.Loop() {
				s.plannedMap()
			}
		})
	}
}
