package domainevent

import "time"

// CheckStarted: a check of an edit to a file began, before any tool ran (#891).
type CheckStarted struct {
	File string
	Root string
}

func (CheckStarted) event() {}

// CheckEnded: a check of an edit to a file gave its verdict.
type CheckEnded struct {
	File          string
	Verdict       string
	Cause         string
	Took          time.Duration
	MutantsOff    bool          // the mutant runs of the check were switched off
	BindingsLoads int           // the loads of the type checker (#2234)
	BindingsTook  time.Duration // all of these loads
}

func (CheckEnded) event() {}

// CheckStoppedAtRed: the dirty run of a test edit was red and no package had
// to run as a whole, so its check skipped the refresh of the coverage map and
// the runs of further tests (#2361, Q181). The rule for pre-existing failures
// (Q120) judges the run after this event, so the verdict can differ from red.
type CheckStoppedAtRed struct{}

func (CheckStoppedAtRed) event() {}

// StoreLookupsCounted: a check counted the lookups in its outcome store (#1591).
type StoreLookupsCounted struct {
	Lookups int
	Took    time.Duration // all of them together
}

func (StoreLookupsCounted) event() {}

// CheckpointEnded: a checkpoint, the check of a tree against a base, gave its
// verdict (#276).
type CheckpointEnded struct {
	Base          string
	Verdict       string
	Cause         string
	Took          time.Duration
	MutantsOff    bool          // the mutant runs of the checkpoint were switched off
	BindingsLoads int           // the loads of the type checker (#2234)
	BindingsTook  time.Duration // all of these loads
}

func (CheckpointEnded) event() {}

// FirstPassRan: the packages of a first pass ran one at a time until one
// passed (#418).
type FirstPassRan struct {
	Packages int  // the units of the first pass
	Reached  int  // those of them that have a result
	Fallback bool // the transition still asks for a plain rerun
}

func (FirstPassRan) event() {}

// LastGreenUpstreamMoved: the base of upstream under the last green moved and
// delivered files (#1254).
type LastGreenUpstreamMoved struct {
	Old   string
	New   string
	Files []string
}

func (LastGreenUpstreamMoved) event() {}

// SkipBaseRan: the units that fail after an edit ran at the skip base.
type SkipBaseRan struct {
	Units int
	Took  time.Duration
}

func (SkipBaseRan) event() {}

// BashBracketJudged: the changes of a Bash call were judged.
type BashBracketJudged struct {
	Route       string // tree or write
	Production  int    // the changed production files
	Test        int    // the changed test files
	GreenBefore bool   // the tree check ran: the tree was green before the call
	RefsMoved   bool
	PutBack     bool
	Took        time.Duration
}

func (BashBracketJudged) event() {}
