package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A problem asking was first, such as a mutant it can't move back, is no
// verdict yet: pass two runs on all survivors, and was is asked again only
// for those pass two misses, as before Q125 (#1267, roborev 646). A mutant
// pass two kills then blocks nothing.
func TestLostOfWasProblemFallsBackToPassTwo(t *testing.T) {
	unmovable := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	was := func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		if slices.Contains(missed, unmovable) {
			return nil, "todd could not move the mutant back"
		}
		return nil, ""
	}
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		return slices.DeleteFunc(slices.Clone(missed), func(m lang.Mutant) bool { return m == unmovable }), ""
	}

	if v := judge.OfLost(lostAnswer([]lang.Mutant{unmovable}, was, passTwo, func(l []lang.Mutant) ([]lang.Mutant, string) { return l, "" })); v.Verdict != "allow" {
		t.Errorf("verdict %+v; want allow: pass two kills the mutant was could not move", v)
	}
}
