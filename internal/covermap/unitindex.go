package covermap

import (
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// UnitIndex is a map's units by the lines they ran and by their names
// (#929): what a scan of the units answers, at a lookup each, in the
// units' order.
type UnitIndex struct {
	units  []lang.Unit
	failed []int                    // the units that failed: they cover every line
	ran    map[string]map[int][]int // clean file -> line -> the units that ran it
	named  map[lang.UnitID][]int    // package, test -> the units of that name
}

// Covering is Covering of a mutant on line n of file.
func (x UnitIndex) Covering(file string, n int) []lang.Unit {
	return x.of(x.failed, x.ran[filepath.Clean(file)][n])
}

// Called are the units named by one of tests.
func (x UnitIndex) Called(tests []lang.Unit) []lang.Unit {
	var at [][]int
	for _, t := range tests {
		at = append(at, x.named[lang.UnitID{t.Package, t.Test}])
	}
	return x.of(at...)
}

// of are the units at the positions in lists, in the units' order, each
// once.
func (x UnitIndex) of(lists ...[]int) []lang.Unit {
	var out []lang.Unit
	for _, i := range slices.Compact(slices.Sorted(slices.Values(slices.Concat(lists...)))) {
		out = append(out, x.units[i])
	}
	return out
}

// IndexOf indexes units.
func IndexOf(units []lang.Unit) UnitIndex {
	x := UnitIndex{units: units, ran: map[string]map[int][]int{}, named: map[lang.UnitID][]int{}}
	for i, u := range units {
		if u.Failed {
			x.failed = append(x.failed, i)
		}
		k := lang.UnitID{u.Package, u.Test}
		x.named[k] = append(x.named[k], i)
		for _, b := range u.Ran {
			f := filepath.Clean(b.File)
			if x.ran[f] == nil {
				x.ran[f] = map[int][]int{}
			}
			for n := b.From; n <= b.To; n++ {
				x.ran[f][n] = append(x.ran[f][n], i)
			}
		}
	}
	return x
}
