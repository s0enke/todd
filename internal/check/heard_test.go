package check

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// hear makes c emit its domain events to the memory that it returns, and to no file
// that TODD_METRICS names (#1883).
func hear(c *runner.Config) *domaineventtest.Memory {
	heard := &domaineventtest.Memory{}
	c.Events, c.Metrics = heard, ""
	return heard
}

// eventsOf are the events of type E that heard has, in the order heard (#1883).
func eventsOf[E domainevent.Event](heard *domaineventtest.Memory) []E {
	var out []E
	for _, e := range heard.Events() {
		if of, ok := e.(E); ok {
			out = append(out, of)
		}
	}
	return out
}

// toolsRan counts the tool runs that heard has. It wants no end, because
// checkTest called alone emits none: a test that wants no run also calls
// wantEnded, or hears an edit that runs a tool.
func toolsRan(heard *domaineventtest.Memory) int {
	return len(eventsOf[domainevent.ToolRan](heard))
}

// wantEnded fails t if heard has no end of a check or of a checkpoint. A test
// that wants no event of a kind asks it first: then the silence is of a check
// that ran and told its events.
func wantEnded(t *testing.T, heard *domaineventtest.Memory) {
	t.Helper()
	if len(eventsOf[domainevent.CheckEnded](heard)) == 0 && len(eventsOf[domainevent.CheckpointEnded](heard)) == 0 {
		t.Fatalf("got the events %+v, want the end of a check among them", heard.Events())
	}
}

// listingsRan counts the listing runs of the mutation tool (toy's MutantList)
// that heard has, of a check that ended.
func listingsRan(t *testing.T, heard *domaineventtest.Memory) int {
	t.Helper()
	wantEnded(t, heard)
	list, _ := toy.Toy{}.MutantList(".", nil)
	n := 0
	for _, run := range eventsOf[domainevent.ToolRan](heard) {
		if len(run.Argv) >= len(list) && slices.Equal(run.Argv[:len(list)], list) {
			n++
		}
	}
	return n
}

// mutantsRan says whether heard has a run of pass one or a mutant run of pass
// two, of a check that ended.
func mutantsRan(t *testing.T, heard *domaineventtest.Memory) bool {
	t.Helper()
	wantEnded(t, heard)
	return len(eventsOf[domainevent.PassOneRunPlanned](heard)) > 0 || len(eventsOf[domainevent.MutantNeededPassTwo](heard)) > 0
}
