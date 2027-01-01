package domainevent

import (
	"time"

	"github.com/s0enke/todd/internal/savedby"
)

// ToolRan: a tool run ended, or it did not start (#75).
type ToolRan struct {
	Argv     []string
	Took     time.Duration
	Exit     int // -1: never started or never waited for
	TimedOut bool
}

func (ToolRan) event() {}

// ToolStderrKept: a command failed and wrote to its stderr (#940).
type ToolStderrKept struct {
	Argv   []string
	Stderr []string // the last lines
}

func (ToolStderrKept) event() {}

// TestFailed: a unit failed in a run (#802).
type TestFailed struct {
	Package   string
	Test      string
	Output    string // the last lines
	Truncated int    // the lines cut off before Output
}

func (TestFailed) event() {}

// StoredRunTaken: a units run was taken from the outcome store (#349).
type StoredRunTaken struct {
	Argv  []string
	Clone savedby.Clone // whose the run is (#2084)
}

func (StoredRunTaken) event() {}

// PackageTimed: a package's tests ran against the time expected for them (#515).
type PackageTimed struct {
	Package    string
	ExpectedMs any // int64 ms, or nil: a unit of it has no time
	Actual     time.Duration
	Result     string        // pass or fail
	Limit      time.Duration // the limit its test call got
}

func (PackageTimed) event() {}

// StoreHits: a run took results from the outcome store (#698).
type StoreHits struct {
	Store string
	Hits  []savedby.Clone // one for each hit: whose it is (#2084)
	Runs  int             // those left to run
}

func (StoreHits) event() {}

// StoreMissOfTests: a question found nothing in the outcome store (#1595).
type StoreMissOfTests struct {
	Store string
	Runs  int // those left to run
}

func (StoreMissOfTests) event() {}
