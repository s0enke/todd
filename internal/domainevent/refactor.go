package domainevent

import "time"

// LostSinceHeld: of the mutants missed since the last green, some were held
// at it. Pass two runs on those (#1277).
type LostSinceHeld struct {
	Missed int
	Held   int
}

func (LostSinceHeld) event() {}

// ChangedTestsSinceJudged: the test files changed since the last green were
// judged (#1579).
type ChangedTestsSinceJudged struct {
	Tests           int
	LastGreenMapped bool          // the last green had to be mapped first
	MapMs           int64         // of that map run, in ms
	Took            time.Duration // with the map run
	Cause           string
}

func (ChangedTestsSinceJudged) event() {}

// DeclarationsJudged: the declaration mutants of a test edit ran on the tree
// after the edit (#855).
type DeclarationsJudged struct {
	Mutants int
	Settled int
	Stored  int
	Runs    int
	Took    time.Duration
}

func (DeclarationsJudged) event() {}
