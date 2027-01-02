package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
)

// The listener hears where the event comes from: the check and the route of
// the run config (#1886).
func TestEmitHandsTheOriginToTheListener(t *testing.T) {
	var heard domaineventtest.Memory
	event := domainevent.MutantNeededPassTwo{ID: "m1"}

	Exec{CheckID: "c1", Route: "weakened", Events: &heard}.Emit(event)

	want := []domaineventtest.Heard{{Of: domainevent.Origin{CheckID: "c1", Route: "weakened"}, Event: event}}
	if got := heard.Heard(); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}
