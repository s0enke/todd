package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/runner"
)

// The listener that was set before the check hears the origin of each event
// too (#1886): the recorder hands it on.
func TestRecordedHandsTheOriginOn(t *testing.T) {
	event := domainevent.MutantNeededPassTwo{ID: "m1"}
	var before domaineventtest.Memory

	recorded(runner.Config{Exec: runner.Exec{CheckID: "c1", Route: "weakened", Events: &before}}, func(c runner.Config) judge.Verdict {
		c.Emit(event)
		return judge.Allow("red")
	})

	want := []domaineventtest.Heard{{Of: domainevent.Origin{CheckID: "c1", Route: "weakened"}, Event: event}}
	if got := before.Heard(); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}
