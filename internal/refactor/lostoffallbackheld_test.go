package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// On the fallback after a was problem, only what pass two leaves and was
// holds is confirmed (roborev 1939): a mutant the edited tests did not
// detect at the last green runs no confirmation.
func TestLostOfFallbackConfirmsOnlyHeld(t *testing.T) {
	unmovable := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	held := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "m"}
	unheld := lang.Mutant{File: "calc.toy", Line: 3, Mutator: "m"}
	was := func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		if slices.Contains(missed, unmovable) {
			return nil, "todd could not move the mutant back"
		}
		return map[lang.Mutant]bool{held: true}, ""
	}
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		return slices.DeleteFunc(slices.Clone(missed), func(m lang.Mutant) bool { return m == unmovable }), ""
	}
	var asked []lang.Mutant
	confirm := func(lost []lang.Mutant) ([]lang.Mutant, string) {
		asked = append(asked, lost...)
		return nil, ""
	}

	v := judge.OfLost(lostAnswer([]lang.Mutant{unmovable, held, unheld}, was, passTwo, confirm))

	if !slices.Equal(asked, []lang.Mutant{held}) || v.Verdict != "allow" {
		t.Errorf("confirmed %v, verdict %+v; want only the held mutant confirmed, allow", asked, v)
	}
}
