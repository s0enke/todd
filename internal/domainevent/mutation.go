package domainevent

import (
	"time"

	"github.com/s0enke/todd/internal/savedby"
)

// StoreHitOfRun: the outcome store had the report of a run (#698).
type StoreHitOfRun struct {
	Store string
	Argv  []string      // the run's key
	Clone savedby.Clone // whose the report is (#2084)
}

func (StoreHitOfRun) event() {}

// StoreHitOfPackage: the outcome store had the report of a package's run.
type StoreHitOfPackage struct {
	Store   string
	Package string
	Clone   savedby.Clone // whose the report is
}

func (StoreHitOfPackage) event() {}

// StoreMissOfRun: the outcome store had no report (#1596) or no outcome
// (#1595) of a run.
type StoreMissOfRun struct {
	Store string
	Argv  []string // the key of a report; the command of a units run, with its real limit
}

func (StoreMissOfRun) event() {}

// StoreMissOfPackage: the outcome store had no report of a package's run.
type StoreMissOfPackage struct {
	Store   string
	Package string
}

func (StoreMissOfPackage) event() {}

// StoreHitOfMutant: the outcome store had a mutant's result.
type StoreHitOfMutant struct {
	Store  string
	File   string
	Mutant string        // its id
	Clone  savedby.Clone // whose the result is
}

func (StoreHitOfMutant) event() {}

// StoreMissOfMutant: the outcome store had no result of a mutant (#1596).
type StoreMissOfMutant struct {
	Store  string
	File   string
	Mutant string // its id
}

func (StoreMissOfMutant) event() {}

// DetectionMapHit: pass one has an answer of the detection map that holds for
// a function. DetectionMapMissed is its opposite.
type DetectionMapHit struct {
	Key   string        // the key that the answer is under
	Argv  []string      // what the key says of the function and its run
	Clone savedby.Clone // whose the answer is
}

func (DetectionMapHit) event() {}

// DetectionMapAsked: pass one asked the detection map for the mutants of a
// package.
type DetectionMapAsked struct {
	Package string
	Kept    int // the mutants whose answer is kept
	Again   int // the mutants that run again, against their tests
	NewOnly int // the mutants planned to run against new or changed tests only
	Unnamed int // the detected mutants without the test that detected them
}

func (DetectionMapAsked) event() {}

// LostConfirmed: the lost mutants were confirmed one at a time (#549).
type LostConfirmed struct {
	Candidates int
	Tried      int
	Confirmed  int
	Took       time.Duration
}

func (LostConfirmed) event() {}

// TestsSelected: the tests of a package's pass-one run were selected.
type TestsSelected struct {
	Package string
	Whole   string // why the choice is the whole package, of which only passing units may run; "" if it names tests
}

func (TestsSelected) event() {}

// PassOneRunPlanned: pass one knows which shards of a package's mutant run
// have a stored report. The others run next.
type PassOneRunPlanned struct {
	Package     string
	Shards      int
	Stored      int            // the shards with a stored report
	Whole       bool           // the run is of the whole package, not of some functions
	Path        string         // helper, wrapper or listing; wrapper also for a stored report of the helper
	Preamble    *PreambleTimes // nil: no preamble ran
	PreambleWhy string         // why the pass-one helper did not run (#1791); "" if it was not eligible, or ran
}

func (PassOneRunPlanned) event() {}

// PreambleTimes are the times of the preamble of a wrapper run (#1075).
type PreambleTimes struct {
	Took  time.Duration // its wall time
	Timed time.Duration // the timed run of its tests
	Own   time.Duration // its own time
}

// PassOneProgressed: the pass-one helper sent a progress event (#1807). todd
// does not know its fields, so they stay a map.
type PassOneProgressed struct {
	Package string
	Fields  map[string]any
}

func (PassOneProgressed) event() {}

// PassOneCaught: pass one has the results of the mutants that the tests of a
// test package reach, whatever package their files are in (#1148). They come
// from one helper run or from a stored report. Without a helper run for want
// of a CPU time, all of them are in Fallback and Problem says why (#1791).
type PassOneCaught struct {
	Package  string // the test package
	Mutants  int
	Killed   int
	Survived int
	Removed  int // by the type check
	Fallback int // the mutants left to their own runs
	Problem  string
}

func (PassOneCaught) event() {}

// PassOneStatsRead: a pass-one helper report gave its package's counts (#1092).
type PassOneStatsRead struct {
	Package          string
	Ms               int64 // the run's wall time, in ms
	Reruns           int
	OwnBuilds        int
	WholeFallback    bool
	TypeCheckRemoved int
	TypeCheckMs      int64
	TypeCheckProblem string
	VetViews         int
	VetMs            int64
	VetFindings      map[string]int
	CPULimited       int
}

func (PassOneStatsRead) event() {}

// PassOneFellBackWhole: a pass-one helper run fell back to the whole package (#1118).
type PassOneFellBackWhole struct {
	Package string
	Output  string
}

func (PassOneFellBackWhole) event() {}

// StreamLinesSkipped: a pass-one helper wrote lines that are no stream event.
type StreamLinesSkipped struct {
	Package string
	Lines   int
}

func (StreamLinesSkipped) event() {}

// MutantRemovedByTypeCheck: pass one's type check removed a mutant (#1119).
type MutantRemovedByTypeCheck struct {
	Package string
	File    string
	Line    int
	Mutator string
	ID      string
}

func (MutantRemovedByTypeCheck) event() {}

// MutantBuiltAlone: a mutant of pass one fell back to a build of its own (#1165).
type MutantBuiltAlone struct {
	Package string
	File    string
	Line    int
	Mutator string
	ID      string
	Kind    string // of the fallback
}

func (MutantBuiltAlone) event() {}

// MutantRerunAlone: a mutant of pass one ran again alone (#754).
type MutantRerunAlone struct {
	File     string
	Line     int
	Mutator  string
	ID       string
	Detected bool
	TimedOut bool
}

func (MutantRerunAlone) event() {}

// MutantMetPassOne: a mutant met pass one's tests (#754).
type MutantMetPassOne struct {
	File    string
	Line    int
	Mutator string
	ID      string
	Outcome string // killed, survived or unconfirmed
}

func (MutantMetPassOne) event() {}

// MutantRanInTiers: a mutant of pass two met the units of fast packages first (#1291).
type MutantRanInTiers struct {
	File    string
	Line    int
	ID      string
	Fast    int // units
	Slow    int
	SlowRan bool // the fast ones left it alive
}

func (MutantRanInTiers) event() {}
