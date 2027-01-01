package judge

import (
	"slices"
	"strings"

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
func UndetectedOf(left []lang.Mutant, problem string) UndetectedAnswer {
	return UndetectedAnswer{left: left, problem: problem}
}

// NewOf answers with found, or with the problem that stopped it.
func NewOf(found []lang.Mutant, problem string) NewAnswer {
	return NewAnswer{found: found, problem: problem}
}

// LostUnknown answers with the problem that stopped the question.
func LostUnknown(problem string) LostAnswer { return LostAnswer{problem: problem} }

// NoneLost answers that no detection was lost.
func NoneLost() LostAnswer { return LostAnswer{} }

// LostAlone answers for candidates of which confirmed stands alone (Q89).
func LostAlone(candidates, confirmed []lang.Mutant) LostAnswer {
	return LostAnswer{candidates: candidates, lost: confirmed}
}

// LostAmong answers for the mutants missed after the edit, of which was holds
// those detected before it.
func LostAmong(missed, was map[lang.Mutant]bool) LostAnswer {
	a := LostAnswer{each: true}
	for m := range missed {
		if was[m] {
			a.lost = append(a.lost, m)
		}
	}
	return a
}

// ByTests is a, about the detections of tests.
func (a LostAnswer) ByTests(tests []string) LostAnswer { a.tests = tests; return a }

// Since is a, about the test files changed since the last green.
func (a LostAnswer) Since(files []string) LostAnswer { a.since = files; return a }

// Stands says whether a has a loss or a problem, so that a worker needs to
// judge no other test file.
func (a LostAnswer) Stands() bool { return a.problem != "" || len(a.lost) > 0 }

// OfUndetected is the cycle-end gate's verdict (Q57). green: the tests passed
// before the edit, a refactor.
func (a UndetectedAnswer) Verdict(green bool) Verdict {
	switch {
	case a.problem != "":
		return Denied("todd-error", a.problem)
	case green:
		return Refactor(a.left)
	}
	return OverImplemented(a.left)
}

// OfLost is the verdict on a test edit after which the tests pass, or on a
// step of a removal (Q56, Q111).
func (a LostAnswer) Verdict() Verdict {
	switch {
	case a.problem != "":
		return Denied("todd-error", a.problem)
	case len(a.lost) == 0:
		return Allowed("refactor", State{Result: lang.Green})
	}
	v := RefactorLost(a.candidates, a.lost)
	if a.each {
		is := map[lang.Mutant]bool{}
		for _, m := range a.lost {
			is[m] = true
		}
		v = RefactorTests(is, is)
	}
	if len(a.since) > 0 {
		return SinceTests(v, a.since)
	}
	return v
}

// SinceTests is v, a deny of the test files changed since the last green,
// with the way out of it.
func SinceTests(v Verdict, files []string) Verdict {
	if v.Cause == "test-weakened" {
		v.Reason += " (the tests changed since the last green, in " + strings.Join(files, ", ") + "): put the tests back there, or go back to the last commit for the production code too"
	}
	return v
}

// OfWeakened is the verdict on a test edit that ends red (Q71).
func (a LostAnswer) RedVerdict() Verdict {
	switch {
	case a.problem != "":
		return Denied("todd-error", a.problem)
	case len(a.lost) == 0:
		return Allow("red")
	}
	return WeakenedLost(a.tests, a.candidates, a.lost)
}

// OfNew is the verdict on an edit that only adds tests, which pass (Q58).
// refactor is the verdict of the test refactor check before it: not asked,
// no one can say whether the tests are redundant, and it stands.
func (a NewAnswer) Verdict(refactor Verdict) Verdict {
	switch {
	case a.notAsked:
		return refactor
	case a.problem != "":
		return Denied("todd-error", a.problem)
	}
	return AddedTests(a.found)
}

// Unasked is v, the verdict on a test edit, with what the check did not ask:
// the reason of an allow with green tests says it (#2261).
func (v Verdict) Unasked(m mode.Mode, questions []mode.Question) Verdict {
	if v.After != lang.Green.String() {
		return v
	}
	switch {
	case slices.Contains(questions, mode.New):
		v.Reason = "mutants " + string(m) + ": not checked if the new test detects anything new"
	case slices.Contains(questions, mode.Lost):
		v.Reason = "mutants " + string(m) + ": not checked if this edit weakens a test"
	}
	return v
}
