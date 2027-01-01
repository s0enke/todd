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
