package domainevent

import "time"

// LastGreenMapBehind: the map of the last green was behind its record, so
// todd ran the last green to map it again (#1197). The run can have failed.
type LastGreenMapBehind struct {
	File string        // the first test file that the map had another version of
	Took time.Duration // the time of that run
}

func (LastGreenMapBehind) event() {}

// StartRan: todd ran a tree that it had not seen (Q157).
type StartRan struct {
	Result string
	Cause  string // why the tree started
	Units  int    // the units that ran
	Saved  bool   // the record of the start was saved
	Took   time.Duration
}

func (StartRan) event() {}
