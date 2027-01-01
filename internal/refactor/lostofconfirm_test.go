package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// The kills at the last green are confirmed alone only once pass two
// leaves them (#1504): two held mutants, pass two clears the first, and
// only the second is confirmed; it stands, so the edit is test-weakened
// (#1496's case).
func TestLostOfConfirmsWhatPassTwoLeaves(t *testing.T) {
	first := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	second := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "m"}
	was := func([]lang.Mutant) (map[lang.Mutant]bool, string) {
		return map[lang.Mutant]bool{first: true, second: true}, ""
	}
	passTwo := func([]lang.Mutant) ([]lang.Mutant, string) { return []lang.Mutant{second}, "" }
	var asked []lang.Mutant
	confirm := func(lost []lang.Mutant) ([]lang.Mutant, string) {
		asked = append(asked, lost...)
		return lost[:1], ""
	}

	v := judge.OfLost(lostAnswer([]lang.Mutant{first, second}, was, passTwo, confirm))

	if !slices.Equal(asked, []lang.Mutant{second}) || v.Cause != "test-weakened" {
		t.Errorf("confirmed %v, verdict %+v; want only the second confirmed, test-weakened", asked, v)
	}
}

// When pass two clears every held mutant, no confirmation runs (#1504).
func TestLostOfPassTwoClearsAllConfirmsNone(t *testing.T) {
	m := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	was := func([]lang.Mutant) (map[lang.Mutant]bool, string) { return map[lang.Mutant]bool{m: true}, "" }
	passTwo := func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "" }
	confirm := func(lost []lang.Mutant) ([]lang.Mutant, string) {
		t.Errorf("confirmed %v; want no run", lost)
		return lost, ""
	}

	if v := judge.OfLost(lostAnswer([]lang.Mutant{m}, was, passTwo, confirm)); v.Verdict != "allow" {
		t.Errorf("verdict %+v; want allow", v)
	}
}

// A kill at the last green that no run alone repeats is no loss (Q89).
func TestLostOfUnconfirmedAllows(t *testing.T) {
	m := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	was := func([]lang.Mutant) (map[lang.Mutant]bool, string) { return map[lang.Mutant]bool{m: true}, "" }
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) { return missed, "" }
	confirm := func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "" }

	if v := judge.OfLost(lostAnswer([]lang.Mutant{m}, was, passTwo, confirm)); v.Verdict != "allow" {
		t.Errorf("verdict %+v; want allow: no run alone confirms the kill", v)
	}
}

// A problem confirming denies as todd-error, with the problem as the reason.
func TestLostOfConfirmProblem(t *testing.T) {
	m := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	was := func([]lang.Mutant) (map[lang.Mutant]bool, string) { return map[lang.Mutant]bool{m: true}, "" }
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) { return missed, "" }
	confirm := func([]lang.Mutant) ([]lang.Mutant, string) { return nil, "no run" }

	if v := judge.OfLost(lostAnswer([]lang.Mutant{m}, was, passTwo, confirm)); v.Cause != "todd-error" || v.Reason != "no run" {
		t.Errorf("verdict %+v; want todd-error \"no run\"", v)
	}
}

// On the fallback after a was problem (roborev 646), what pass two leaves
// and was holds is confirmed too before it denies (#1504): unconfirmed, it
// allows.
func TestLostOfFallbackConfirms(t *testing.T) {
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
	var asked []lang.Mutant
	confirm := func(lost []lang.Mutant) ([]lang.Mutant, string) {
		asked = append(asked, lost...)
		return nil, ""
	}

	v := judge.OfLost(lostAnswer([]lang.Mutant{unmovable, held}, was, passTwo, confirm))

	if !slices.Equal(asked, []lang.Mutant{held}) || v.Verdict != "allow" {
		t.Errorf("confirmed %v, verdict %+v; want the held mutant confirmed, allow", asked, v)
	}
}
