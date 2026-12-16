package mutation

import (
	"github.com/s0enke/todd/internal/lang"
)

// narrowed is mapped whose mutation run runs only some of the package's
// tests, as a selecting mutator's does: none of them detects sub's mutant.
type narrowed struct{ mapped }

func (n narrowed) Mutation(pkg string, funcs []string) ([]string, string) {
	k := n.mapped
	k.escaped = map[string][]lang.Mutant{"add": k.escaped["add"], "sub": k.killed["sub"]}
	k.killed = map[string][]lang.Mutant{"add": nil, "sub": nil}
	return k.Mutation(pkg, funcs)
}
