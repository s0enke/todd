package lang

import (
	"cmp"
	"slices"
)

// OrderedMutants are mutants in (file, line, id) order, for pass two
// (mutation.DetectedIn, #1889) and lost.FirstConfirmed (#549).
func OrderedMutants(mutants []Mutant) []Mutant {
	ordered := slices.Clone(mutants)
	slices.SortFunc(ordered, func(a, b Mutant) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.ID, b.ID))
	})
	return ordered
}
