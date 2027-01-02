// Package passonererun holds the both-paths contract for the helper's timeout
// rerun (#1092). It is its own package so its first-test-file edit takes todd's
// fast path (#139, Q56): the test drives a mutation run against a real timeout
// on each path and is too costly to mutate under the check's deadline.
package passonererun

import (
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// ids lists a mutant set's mutator-and-id pairs, sorted, for a failure message.
func ids(set map[lang.Mutant]bool) []string {
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m.Mutator+" "+m.ID)
	}
	slices.Sort(out)
	return out
}
