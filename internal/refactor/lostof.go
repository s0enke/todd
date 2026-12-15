package refactor

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// lostOf judges missed, the mutants a test edit's tests miss in pass one
// (Q125, #1267): was says first which of them the edited tests detected at
// the last green, and only those run pass two, as no other can be lost by
// the edit. One that pass two misses too is lost.
func lostOf(missed []lang.Mutant, was func(missed []lang.Mutant) (map[lang.Mutant]bool, string), passTwo func(missed []lang.Mutant) ([]lang.Mutant, string)) judge.Verdict {
	at, problem := was(missed)
	if problem != "" { // e.g. one was can't move back: pass two first, as before Q125 (roborev 646)
		left, problem := passTwo(missed)
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		// was(left) only helps when pass two killed the mutant that gave
		// the problem; if that one is still in left, was fails again.
		at, problem := was(left)
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		gone := map[lang.Mutant]bool{}
		for _, m := range left {
			gone[m] = true
		}
		return judge.RefactorTests(gone, at)
	}
	var held []lang.Mutant
	for _, m := range missed {
		if at[m] {
			held = append(held, m)
		}
	}
	gone := map[lang.Mutant]bool{}
	if len(held) > 0 {
		left, problem := passTwo(held)
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
		for _, m := range left {
			gone[m] = true
		}
	}
	return judge.RefactorTests(gone, at)
}
