package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// On the fallback after a was problem (roborev 646), a survivor pass two
// misses that the edited tests detected at the last green is still lost.
func TestLostOfFallbackLost(t *testing.T) {
	unmovable := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	held := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "m"}
	was := func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		if slices.Contains(missed, unmovable) {
			return nil, "todd could not move the mutant back"
		}
		return map[lang.Mutant]bool{held: true}, ""
	}
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		return slices.DeleteFunc(slices.Clone(missed), func(m lang.Mutant) bool { return m == unmovable }), ""
	}

	if v := judge.OfLost(lostAnswer([]lang.Mutant{unmovable, held}, was, passTwo)); v.Verdict == "allow" {
		t.Errorf("verdict %+v; want a deny: pass two misses the mutant the edited tests detected", v)
	}
}
