package domaineventtest

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
)

// Memory hears each event with its origin (#1886). Events gives the bare
// events, and Heard is a copy. An event that is emitted to it has no origin.
func TestMemoryKeepsTheOriginOfAnEvent(t *testing.T) {
	first, second := domainevent.MutantNeededPassTwo{ID: "m1"}, domainevent.MutantNeededPassTwo{ID: "m2"}
	of := domainevent.Origin{CheckID: "c1", Route: "weakened"}
	var m Memory
	var l domainevent.Listener = &m

	l.Hear(of, first)
	m.Emit(second)
	m.Heard()[0] = Heard{}

	if got, want := m.Heard(), []Heard{{of, first}, {domainevent.Origin{}, second}}; !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
	if got, want := m.Events(), []domainevent.Event{first, second}; !slices.Equal(got, want) {
		t.Errorf("events %v, want %v", got, want)
	}
}
