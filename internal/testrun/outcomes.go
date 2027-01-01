package testrun

import "github.com/s0enke/todd/internal/lang"

// OutcomeQ asks for the outcome of one run of units on a tree, as a whole.
type OutcomeQ struct {
	Root   string            // the project's root
	Files  map[string]string // files set over the root's
	Units  []lang.Unit       // nil: all tests
	Mutant *lang.Mutant      // the mutant in Files whose own run it is; nil: a run of units
}

// OutcomeA is the answer to OutcomeQ. The zero answer is that of a run that is
// not stored.
type OutcomeA struct {
	Result  lang.Result
	Cause   string               // why amber, or red from no unit, as the adapter's code
	Units   map[lang.UnitID]bool // whether each unit passed
	Stored  bool                 // from an earlier run
	Problem string               // why the run failed
}

// Outcomes answers for the outcomes of whole runs of units.
type Outcomes interface {
	// Stored is the stored outcome, if there is one. Nothing runs.
	Stored(q OutcomeQ) OutcomeA
	// Outcome is the stored outcome, or that of a run, which is then kept.
	Outcome(q OutcomeQ) OutcomeA
}
