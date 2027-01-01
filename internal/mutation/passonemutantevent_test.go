package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/runner"
)

// eventsOf are the events of type E that heard has, in the order heard. It is
// metricsNamed for events (#1880).
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var out []E
	for _, e := range heard.Events() {
		if of, ok := e.(E); ok {
			out = append(out, of)
		}
	}
	return out
}

// The mutants of a pass-one report are told in a fixed order (#1880): first
// the killed ones, then the survivors, then the unconfirmed ones. Some
// repeats rule out an order by chance.
func TestLogPassOneHasAFixedOrderOfOutcomes(t *testing.T) {
	want := []domainevent.MutantMetPassOne{
		{ID: "k1", Outcome: "killed"}, {ID: "k2", Outcome: "killed"},
		{ID: "e1", Outcome: "survived"},
		{ID: "u1", Outcome: "unconfirmed"},
	}
	for range 20 {
		var heard domaineventtest.Memory
		var c runner.Config
		c.Events = &heard

		logPassOne(metricResolving{}, resolveRun{}, c, []byte("u u1\nk k1\ne e1\nk k2\n"))

		if got := eventsOf[domainevent.MutantMetPassOne](&heard); !slices.Equal(got, want) {
			t.Fatalf("events %+v, want %+v", got, want)
		}
	}
}
