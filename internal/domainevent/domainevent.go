// Package domainevent holds the domain events (#1805): typed facts about what
// happened while todd worked. It has two ports: core code emits the events
// through the Emitter, and the Listener hears them with their origin. Of todd
// it imports only savedby, and nothing that does I/O.
package domainevent

import "time"

// Event is a domain event. Only the types of this package are events.
type Event interface{ event() }

// Emitter is the port that core code emits domain events through. Emit is a
// plain synchronous call.
type Emitter interface{ Emit(Event) }

// Listener is the port that hears the events of a run config, each with where
// it comes from. Hear is a plain synchronous call.
type Listener interface{ Hear(of Origin, e Event) }

// Origin is where an event comes from: what the run config knows and the
// event does not.
type Origin struct {
	CheckID string // the check (#802); "" outside one
	Route   string // the judging of changed tests (#1463); "" outside one
}

// MutantNeededPassTwo: a mutant ran against the units of the coverage map
// that reach it. Pass two emits it, and so does the run of the same kind on
// the tree before a test edit, so one check can emit two for one mutant.
type MutantNeededPassTwo struct {
	File     string
	Line     int
	Mutator  string
	ID       string
	Units    int           // the units of its full plan
	Survived bool          // no unit detected it
	Package  string        // of the unit that detected it; "" if none can be told
	Test     string        // that unit's test
	Took     time.Duration // all runs of the mutant
}

func (MutantNeededPassTwo) event() {}

// DetectionMapKeyNotUsed: pass one could not use a narrower key of the
// detection map, and why. Only a wider one can have the answer (#2068, #2069).
type DetectionMapKeyNotUsed struct {
	Key      string // the narrower key: functions or reach
	Package  string
	Function string // "" if the reason counts for the whole package
	Mutant   string // the mutant whose record is the reason; "" for none
	Why      string
}

func (DetectionMapKeyNotUsed) event() {}

// DetectionMapMissed: pass one has no answer of the detection map that holds
// for a function. A function with a chosen test without an id is not looked up.
type DetectionMapMissed struct {
	Key  string   // the narrowest key that the answer could be under
	Argv []string // what the key says of the function and its run
}

func (DetectionMapMissed) event() {}

// MapKind is how a question for the coverage map was answered.
type MapKind string

const (
	MapStale  MapKind = "stale"  // only the stale units ran
	MapFull   MapKind = "full"   // every unit ran
	MapKept   MapKind = "kept"   // no unit ran, but a test binary was built for its order
	MapUnread MapKind = "unread" // the tree could not be read
)

// CoverageMapRan: a question for the coverage map of a tree ran units, or
// built a test binary, or could not read the tree (#532).
type CoverageMapRan struct {
	Took     time.Duration
	Kind     MapKind
	Units    int    // the units that ran; 0 of a failed run
	Total    int    // the units the map holds; 0 of a failed run
	TimedOut bool   // of a failed run
	Problem  string // of a failed run; "" otherwise
	// The stale entries by cause (#1015).
	ByFunc, ByDir, ByTest, ByRead, ByUnseen, ByDecl, ByConv, ByLink int

	WholePkgs   int           // the packages that are stale whole
	ByFailed    int           // the units that ran again as they failed in another tree (#2095)
	OrderBuilds int           // the builds for an order of initialization (#2233)
	OrderTook   time.Duration // all of these builds
	Times       *MapTimes     // nil: not measured
}

// MapTimes is where the time of a map run went (#1511).
type MapTimes struct {
	Build, Tests, Sets time.Duration
	Packages           []PackageTime
}

// PackageTime is the time of the build and of the test list of one package.
type PackageTime struct {
	Package     string
	Build, List time.Duration
}

func (CoverageMapRan) event() {}
