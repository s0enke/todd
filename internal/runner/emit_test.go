package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// The listener hears the event itself, with the check and the route of the
// config as its origin (#802, #1463).
func TestEmitHandsTheEventToTheListener(t *testing.T) {
	var heard domaineventtest.Memory
	event := domainevent.MutantNeededPassTwo{ID: "m1", Took: time.Second}

	Exec{Events: &heard, CheckID: "c1", Route: "weakened"}.Emit(event)

	want := []domaineventtest.Heard{{Of: domainevent.Origin{CheckID: "c1", Route: "weakened"}, Event: event}}
	if got := heard.Heard(); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

// A config with no listener takes each event and does nothing with it.
func TestEmitWithNoListenerDoesNothing(t *testing.T) {
	Exec{}.Emit(domainevent.TestsSelected{Package: "calc"})
}
