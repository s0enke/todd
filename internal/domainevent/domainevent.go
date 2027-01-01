// Package domainevent holds the domain events (#1805): typed facts about what
// happened while todd worked, and the Emitter, the port they go through. It
// imports nothing else of todd.
package domainevent

import "time"

// Event is a domain event. Only the types of this package are events.
type Event interface{ event() }

// Emitter is the port that core code emits domain events through. Emit is a
// plain synchronous call.
type Emitter interface{ Emit(Event) }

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
