package domainevent

import (
	"time"

	"github.com/s0enke/todd/internal/savedby"
)

// StoreMissOfTests: a run looked for stored results of tests, and the outcome
// store had none (#698).
type StoreMissOfTests struct {
	Store string
	Runs  int // those left to run
}

func (StoreMissOfTests) event() {}

// OrderUnknown: packages have no order of initialization to compare, so their
// tests run whole (#2233).
type OrderUnknown struct {
	Reason   string
	Packages []string // all with this reason
}

func (OrderUnknown) event() {}

// MapRefreshed: a refresh of the coverage map chose the map that it starts
// from (#1769).
type MapRefreshed struct {
	Took   time.Duration // from the first stale read to the choice (#1964)
	Gate   string        // open or closed
	Picked string        // kept or proven
	Kept   int           // how many units the kept map leaves stale
	Proven []int         // the same of each proven map that can answer
	Clone  savedby.Clone // whose the picked map is (#2084)
}

func (MapRefreshed) event() {}
