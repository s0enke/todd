package covcache

import (
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Weight is how many units a run of the affected units (every unit if nil)
// asks for: those of m it covers, and one for each that covers none, such
// as a new test.
func Weight(units []lang.Unit, m lang.CoverageMap) int {
	if units == nil {
		return len(m.Units)
	}
	n := 0
	for _, u := range m.Units {
		if slices.ContainsFunc(units, func(a lang.Unit) bool { return Covers(a, u) }) {
			n++
		}
	}
	for _, a := range units {
		if !slices.ContainsFunc(m.Units, func(u lang.Unit) bool { return Covers(a, u) }) {
			n++
		}
	}
	return n
}

// Covers says whether a run of a runs u: a itself, a data set of it, or a
// test of the package that a names whole.
func Covers(a, u lang.Unit) bool {
	return a.Package == u.Package && (a.Test == "" || a.Test == u.Test || strings.HasPrefix(u.Test, a.Test+"/"))
}

// Wide says whether a run that asks for asks units is wide, the gate open:
// more than 1 in 100 of those of the last green's map.
func Wide(asks, total int) bool {
	return asks*100 > total
}
