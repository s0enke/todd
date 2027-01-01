package judge

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutants/mode"
)

// The answers of the mutant module (internal/mutants) to the mutant questions
// (GLOSSARY.md), one type for each. Their fields are closed: a check cannot
// read an empty list as "nothing found" when the question was not asked, or
// not answered. It hands the answer to the verdict function beside it.

// UndetectedAnswer says which mutants of a production change no test detects.
type UndetectedAnswer struct {
	notAsked bool
	problem  string
	left     []lang.Mutant
}

// LostAnswer says which mutants that were detected before a test edit are not
// detected after it.
type LostAnswer struct {
	notAsked         bool
	problem          string
	candidates, lost []lang.Mutant // seemingly lost, and those that a run alone confirmed (Q89)
	each             bool          // each of lost was confirmed, not only the first
	tests            []string      // the touched tests of an edit that ends red (Q71)
	since            []string      // the test files changed since the last green (#1579)
}

// NewAnswer says which mutants only the added tests of an edit detect.
type NewAnswer struct {
	notAsked bool
	problem  string
	found    []lang.Mutant
}

// The answers of a question that the mode does not ask.
var (
	UndetectedNotAsked = UndetectedAnswer{notAsked: true}
	LostNotAsked       = LostAnswer{notAsked: true}
	NewNotAsked        = NewAnswer{notAsked: true}
)

// UndetectedOf answers with left, or with the problem that stopped it.
func UndetectedOf(left []lang.Mutant, problem string) UndetectedAnswer { return UndetectedAnswer{} }

// NewOf answers with found, or with the problem that stopped it.
func NewOf(found []lang.Mutant, problem string) NewAnswer { return NewAnswer{} }

// LostUnknown answers with the problem that stopped the question.
func LostUnknown(problem string) LostAnswer { return LostAnswer{} }

// NoneLost answers that no detection was lost.
func NoneLost() LostAnswer { return LostAnswer{} }

// LostAlone answers for candidates of which confirmed stands alone (Q89).
func LostAlone(candidates, confirmed []lang.Mutant) LostAnswer { return LostAnswer{} }

// LostAmong answers for the mutants missed after the edit, of which was holds
// those detected before it.
func LostAmong(missed, was map[lang.Mutant]bool) LostAnswer { return LostAnswer{} }

// ByTests is a, about the detections of tests.
func (a LostAnswer) ByTests(tests []string) LostAnswer { return LostAnswer{} }

// Since is a, about the test files changed since the last green.
func (a LostAnswer) Since(files []string) LostAnswer { return LostAnswer{} }

// Stands says whether a has a loss or a problem, so that a worker needs to
// judge no other test file.
func (a LostAnswer) Stands() bool { return false }

// OfUndetected is the cycle-end gate's verdict (Q57). green: the tests passed
// before the edit, a refactor.
func OfUndetected(a UndetectedAnswer, green bool) Verdict { return Verdict{} }

// OfLost is the verdict on a test edit after which the tests pass, or on a
// step of a removal (Q56, Q111).
func OfLost(a LostAnswer) Verdict { return Verdict{} }

// SinceTests is v, a deny of the test files changed since the last green,
// with the way out of it.
func SinceTests(v Verdict, files []string) Verdict { return Verdict{} }

// OfWeakened is the verdict on a test edit that ends red (Q71).
func OfWeakened(a LostAnswer) Verdict { return Verdict{} }

// OfNew is the verdict on an edit that only adds tests, which pass (Q58).
// refactor is the verdict of the test refactor check before it: not asked,
// no one can say whether the tests are redundant, and it stands.
func OfNew(a NewAnswer, refactor Verdict) Verdict { return Verdict{} }

// Unasked is v, the verdict on a test edit, with what the check did not ask:
// the reason of an allow with green tests says it (#2261).
func (v Verdict) Unasked(m mode.Mode, questions []mode.Question) Verdict { return Verdict{} }
