package mutation

import (
	"slices"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// byChild are the tests of units, each once, that reach mutant m through a
// child process (#1740); m is at its statement's start line (AtStatement). A
// unit with no block on that line reaches a declaration, or a line another
// stands for: any block a child ran counts then.
func byChild(units []lang.Unit, m lang.Mutant) []string {
	isChild := func(b lang.Block) bool { return b.Child }
	var out []string
	for _, u := range units {
		var here []lang.Block
		for _, b := range u.Ran {
			if len(covcache.Covering([]lang.Unit{{Ran: []lang.Block{b}}}, m)) > 0 {
				here = append(here, b)
			}
		}
		if here == nil {
			here = u.Ran
		}
		if slices.ContainsFunc(here, isChild) && !slices.Contains(out, u.Test) {
			out = append(out, u.Test)
		}
	}
	return out
}
