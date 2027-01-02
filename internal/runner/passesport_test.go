package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// eventsOf are the events of type E that heard has, in the order heard
// (#1882).
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var out []E
	for _, e := range heard.Events() {
		if of, ok := e.(E); ok {
			out = append(out, of)
		}
	}
	return out
}

// The port for the package pass asks the store of the check: a package with no
// stored pass is told as a miss to the listener of the check (#1595).
func TestPassesAsksTheStoreOfTheCheck(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	var heard domaineventtest.Memory
	c := LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}
	c.Events, c.Metrics = &heard, "" // no file that TODD_METRICS names

	Passes(git.Adapter{}, c).Passes(testrun.PassesQ{Root: root, Units: []lang.Unit{{Package: "p"}}})

	want := []domainevent.StoreMissOfTests{{Store: "package pass", Runs: 1}}
	if got := eventsOf[domainevent.StoreMissOfTests](&heard); !slices.Equal(got, want) {
		t.Errorf("misses %+v, want %+v", got, want)
	}
}
