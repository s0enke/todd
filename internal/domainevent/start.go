package domainevent

import "time"

// LastGreenMappedAgain: the map of the last green was behind its record, so
// the last green was mapped again (#1197).
type LastGreenMappedAgain struct {
	File string // the first test file that the map had another version of
	Took time.Duration
}

func (LastGreenMappedAgain) event() {}

// StartRan: todd ran a tree that it had not seen (Q157).
type StartRan struct {
	Result string
	Cause  string // why the tree started
	Units  int    // the units that ran
	Saved  bool   // the record of the start was saved
	Took   time.Duration
}

func (StartRan) event() {}
