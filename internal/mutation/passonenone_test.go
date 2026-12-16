package mutation

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// lineNumbers are the mutants' lines, sorted.
func lineNumbers(ms []lang.Mutant) []int {
	var out []int
	for _, m := range ms {
		out = append(out, m.Line)
	}
	slices.Sort(out)
	return out
}
