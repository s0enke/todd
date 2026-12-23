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
	covers := func(blocks []lang.Block) bool {
		return len(covcache.Covering([]lang.Unit{{Ran: blocks}}, m)) > 0
	}
	var out []string
	for _, u := range units {
		var kids []lang.Block
		for _, b := range u.Ran {
			if b.Child {
				kids = append(kids, b)
			}
		}
		by := covers(kids) || (len(kids) > 0 && !covers(u.Ran))
		if by && !slices.Contains(out, u.Test) {
			out = append(out, u.Test)
		}
	}
	return out
}
