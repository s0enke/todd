package domaineventtest

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// Memory gives the events it heard, in the order heard, as a copy: what a
// caller does to them changes nothing in Memory.
func TestMemoryKeepsTheEventsItHears(t *testing.T) {
	first, second := domainevent.MutantNeededPassTwo{ID: "m1"}, domainevent.MutantNeededPassTwo{ID: "m2"}
	var m Memory
	var e domainevent.Emitter = &m

	e.Emit(first)
	e.Emit(second)
	m.Events()[0] = second

	if got, want := m.Events(), []domainevent.Event{first, second}; !slices.Equal(got, want) {
		t.Errorf("events %v, want %v", got, want)
	}
}
