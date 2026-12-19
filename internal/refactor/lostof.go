package refactor

import (
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// lostOf judges missed, the mutants a test edit's tests miss in pass one
// (Q125, #1267): was says first which of them the edited tests detected at
// the last green, and only those run pass two, as no other can be lost by
// the edit. One that pass two misses too is lost once confirm repeats its
// kill alone (Q89): only those pass two leaves confirm, so a loss that pass
// two clears costs no run (#1504).
func lostOf(missed []lang.Mutant, was func(missed []lang.Mutant) (map[lang.Mutant]bool, string), passTwo func(missed []lang.Mutant) ([]lang.Mutant, string), confirm ...func(lost []lang.Mutant) ([]lang.Mutant, string)) judge.Verdict {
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
		return standing(left, at, confirm)
	}
	var held []lang.Mutant
	for _, m := range missed {
		if at[m] {
			held = append(held, m)
		}
	}
	var left []lang.Mutant
	if len(held) > 0 {
		left, problem = passTwo(held)
		if problem != "" {
			return judge.Denied("todd-error", problem)
		}
	}
	return standing(left, at, confirm)
}

// standing judges left, the mutants pass two leaves: of those at holds, the
// first confirm confirms alone is lost (Q89). With none held, confirm runs
// nothing.
func standing(left []lang.Mutant, at map[lang.Mutant]bool, confirm []func(lost []lang.Mutant) ([]lang.Mutant, string)) judge.Verdict {
	gone := map[lang.Mutant]bool{}
	var lost []lang.Mutant
	for _, m := range left {
		gone[m] = true
		if at[m] {
			lost = append(lost, m)
		}
	}
	if len(confirm) == 0 { // transitional: goes with #1504's contract step, once TestLostOfFallbackLost passes a confirm
		return judge.RefactorTests(gone, at)
	}
	if len(lost) == 0 {
		return judge.Allowed("refactor", judge.State{Result: lang.Green})
	}
	confirmed, problem := confirm[0](lost)
	if problem != "" {
		return judge.Denied("todd-error", problem)
	}
	return judge.RefactorLost(lost, confirmed)
}
