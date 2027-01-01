package judge

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
)

// The verdict on each answer to a mutant question (GLOSSARY.md). A question
// that was not asked, or was not answered, never reads as nothing found.
func TestVerdictOfAnAnswer(t *testing.T) {
	m, n := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "x"}, lang.Mutant{File: "calc.toy", Line: 3, Mutator: "y"}
	both, one := map[lang.Mutant]bool{m: true, n: true}, map[lang.Mutant]bool{m: true}
	green := State{Result: lang.Green}
	refactor, broken := Allowed("refactor", green), Denied("todd-error", "no map")
	lostBoth := RefactorLost([]lang.Mutant{m, n}, []lang.Mutant{m})
	for name, tc := range map[string]struct{ got, want Verdict }{
		"undetected, not asked":     {OfUndetected(UndetectedNotAsked, false), Allowed("red", green)},
		"undetected, a problem":     {OfUndetected(UndetectedOf(nil, "no map"), false), broken},
		"undetected, red to green":  {OfUndetected(UndetectedOf([]lang.Mutant{m}, ""), false), OverImplemented([]lang.Mutant{m})},
		"undetected, a refactor":    {OfUndetected(UndetectedOf([]lang.Mutant{m}, ""), true), Refactor([]lang.Mutant{m})},
		"lost, not asked":           {OfLost(LostNotAsked), refactor},
		"lost, a problem":           {OfLost(LostUnknown("no map")), broken},
		"lost, none":                {OfLost(NoneLost()), refactor},
		"lost, one stands alone":    {OfLost(LostAlone([]lang.Mutant{m, n}, []lang.Mutant{m})), lostBoth},
		"lost, none stands alone":   {OfLost(LostAlone([]lang.Mutant{m, n}, nil)), refactor},
		"lost, each missed one":     {OfLost(LostAmong(both, one)), RefactorTests(both, one)},
		"lost, since the last green": {OfLost(LostAlone([]lang.Mutant{m, n}, []lang.Mutant{m}).Since([]string{"a_test.toy"})), SinceTests(lostBoth, []string{"a_test.toy"})},
		"none lost since":           {OfLost(NoneLost().Since([]string{"a_test.toy"})), refactor},
		"weakened, not asked":       {OfWeakened(LostNotAsked), Allow("red")},
		"weakened, a problem":       {OfWeakened(LostUnknown("no map")), broken},
		"weakened, one lost":        {OfWeakened(LostAlone([]lang.Mutant{m}, []lang.Mutant{m}).ByTests([]string{"test_add"})), WeakenedLost([]string{"test_add"}, []lang.Mutant{m}, []lang.Mutant{m})},
		"new, not asked":            {OfNew(NewNotAsked, refactor), refactor},
		"new, a problem":            {OfNew(NewOf(nil, "no map"), refactor), broken},
		"new, none":                 {OfNew(NewOf(nil, ""), refactor), AddedTests(nil)},
		"new, one":                  {OfNew(NewOf([]lang.Mutant{m}, ""), refactor), AddedTests([]lang.Mutant{m})},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %+v, want %+v", name, tc.got, tc.want)
		}
	}
}

func TestAnswerStands(t *testing.T) {
	for name, tc := range map[string]struct {
		a    LostAnswer
		want bool
	}{
		"none":      {NoneLost(), false},
		"not asked": {LostNotAsked, false},
		"a problem": {LostUnknown("no map"), true},
		"a loss":    {LostAlone(nil, []lang.Mutant{{}}), true},
	} {
		if got := tc.a.Stands(); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestSinceTests(t *testing.T) {
	const way = " (the tests changed since the last green, in a_test.toy, b_test.toy): put the tests back there, or go back to the last commit for the production code too"
	files := []string{"a_test.toy", "b_test.toy"}
	if got := SinceTests(Denied("test-weakened", "r"), files).Reason; got != "r"+way {
		t.Errorf("weakened: got %q", got)
	}
	if got := SinceTests(Denied("todd-error", "r"), files).Reason; got != "r" {
		t.Errorf("a problem: got %q, want it as it was", got)
	}
}

// The hint says what the check did not ask; that of an added test first.
func TestUnasked(t *testing.T) {
	green := Allowed("refactor", State{Result: lang.Green})
	for name, tc := range map[string]struct {
		v         Verdict
		questions []mode.Question
		want      string
	}{
		"all asked":      {green, nil, ""},
		"lost":           {green, []mode.Question{mode.Lost}, "mutants off: not checked if this edit weakens a test"},
		"an added test":  {green, []mode.Question{mode.Lost, mode.New}, "mutants off: not checked if the new test detects anything new"},
		"the tests fail": {Allow("red"), []mode.Question{mode.Lost}, ""},
	} {
		if got := tc.v.Unasked(mode.Off, tc.questions).Reason; got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}
