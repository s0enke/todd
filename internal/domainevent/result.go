package domainevent

import (
	"time"

	"github.com/s0enke/todd/internal/savedby"
)

// AffectedUnitsChosen: the check of a production edit chose the map that says
// which units are affected (#1768).
type AffectedUnitsChosen struct {
	Gate      string        // open or closed
	Picked    string        // last-green or proven
	LastGreen int           // how many units the map of the last green asks for
	Proven    []int         // the same of each proven map that can answer
	Clone     savedby.Clone // whose the picked map is (#2084)
}

func (AffectedUnitsChosen) event() {}

// ProvenMapDecided: a coverage run was or was not saved as a proven map (#1767).
type ProvenMapDecided struct {
	Gate           string // open or closed
	Asked          int
	LastGreenUnits int
	Ran            int
	Saved          bool
	Why            string // why not saved; "" if saved
	Missing        int    // the data sets that the map notes as missing (#2060)
}

func (ProvenMapDecided) event() {}

// RerunRan: the units beside a run's pre-existing failures ran again (#1218).
type RerunRan struct {
	Units   int
	Result  string
	Took    time.Duration
	Problem string
}

func (RerunRan) event() {}
