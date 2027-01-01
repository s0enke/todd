package refactor

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A survivor the edited tests did not detect at the last green can't be lost
// by the edit, so it gets no pass-two run; one they detected does, and is
// lost if pass two misses it too (Q125, #1267).
func TestLostOfAsksWasBeforePassTwo(t *testing.T) {
	held := lang.Mutant{File: "calc.toy", Line: 1, Mutator: "m"}
	other := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "m"}
	was := func(missed []lang.Mutant) (map[lang.Mutant]bool, string) {
		return map[lang.Mutant]bool{held: true}, ""
	}
	var ran []lang.Mutant
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		ran = append(ran, missed...)
		return missed, ""
	}

	v := judge.OfLost(lostAnswer([]lang.Mutant{held, other}, was, passTwo, func(l []lang.Mutant) ([]lang.Mutant, string) { return l, "" }))

	if !slices.Equal(ran, []lang.Mutant{held}) || v.Cause != "test-weakened" {
		t.Errorf("pass two ran %v, verdict %+v; want only the held mutant, test-weakened", ran, v)
	}
}

// With no survivor the edited tests detected at the last green, pass two
// does not run at all (Q125, #1267).
func TestLostOfNoneHeldSkipsPassTwo(t *testing.T) {
	was := func(missed []lang.Mutant) (map[lang.Mutant]bool, string) { return nil, "" }
	passTwo := func(missed []lang.Mutant) ([]lang.Mutant, string) {
		t.Errorf("pass two ran %v; want no run", missed)
		return missed, ""
	}

	if v := judge.OfLost(lostAnswer([]lang.Mutant{{File: "calc.toy", Line: 1, Mutator: "m"}}, was, passTwo, func(l []lang.Mutant) ([]lang.Mutant, string) { return l, "" })); v.Verdict != "allow" {
		t.Errorf("verdict %+v; want allow", v)
	}
}
