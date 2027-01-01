package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// On the fallback after a was problem (roborev 646), a pass two problem
// denies as todd-error with that problem.
func TestLostOfFallbackPassTwoProblem(t *testing.T) {
	was := func([]lang.Mutant) (map[lang.Mutant]bool, string) {
		return nil, "todd could not move the mutant back"
	}
	passTwo := func([]lang.Mutant) ([]lang.Mutant, string) {
		return nil, "pass two did not build"
	}

	v := judge.OfLost(lostAnswer([]lang.Mutant{{File: "calc.toy", Line: 1, Mutator: "m"}}, was, passTwo, func(l []lang.Mutant) ([]lang.Mutant, string) { return l, "" }))
	if v.Cause != "todd-error" || v.Reason != "pass two did not build" {
		t.Errorf("verdict %+v; want todd-error with pass two's problem", v)
	}
}
