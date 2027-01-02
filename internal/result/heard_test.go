package result

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/savedby"
)

// hear makes c emit its events to the memory that it returns, and to no file
// that TODD_METRICS names (#1885).
func hear(c *runner.Config) *domaineventtest.Memory {
	heard := &domaineventtest.Memory{}
	c.Events, c.Metrics = heard, ""
	return heard
}

// eventsOf are the events of type E that heard has, in the order heard.
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var out []E
	for _, e := range heard.Events() {
		if of, ok := e.(E); ok {
			out = append(out, of)
		}
	}
	return out
}

// choicesOf are the choices of the affected units that heard has, in the
// order heard, without whose the picked map is: that has its own test (#2084).
func choicesOf(heard *domaineventtest.Memory) []domainevent.AffectedUnitsChosen {
	choices := eventsOf[domainevent.AffectedUnitsChosen](heard)
	for i := range choices {
		choices[i].Clone = savedby.Unknown
	}
	return choices
}

// wantChoice checks that want is the one choice that heard has; a nil Proven
// stands for no candidate.
func wantChoice(t *testing.T, heard *domaineventtest.Memory, want domainevent.AffectedUnitsChosen) {
	t.Helper()
	if want.Proven == nil {
		want.Proven = []int{}
	}
	if got := choicesOf(heard); !reflect.DeepEqual(got, []domainevent.AffectedUnitsChosen{want}) {
		t.Errorf("heard %+v, want %+v", got, want)
	}
}

// failedOutputs are the outputs of the failed tests that heard has, in the
// order heard.
func failedOutputs(heard *domaineventtest.Memory) []string {
	var out []string
	for _, f := range eventsOf[domainevent.TestFailed](heard) {
		out = append(out, f.Output)
	}
	return out
}
