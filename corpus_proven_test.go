package todd_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Each scenario of the proven maps (#1770, Q140) picks its affected tests
// against a proven map on at least one step, by the events of its checks: one
// that always asks the last green's map would pin nothing of the reuse. The
// ids are the catalogue's, so one without a toy fixture fails its subtest.
func TestProvenScenariosPickAProvenMap(t *testing.T) {
	ids, err := corpus.IDs(corpusDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		if !strings.HasPrefix(id, "proven/") {
			continue
		}
		t.Run(id, func(t *testing.T) {
			var heard domaineventtest.Memory
			c := runner.LoadConfig()
			c.Events = &heard
			playScenario(t, c, toy.Toy{}, "toy", id, readScenario(t, id))
			choices := eventsOf[domainevent.AffectedUnitsChosen](&heard)
			if !slices.ContainsFunc(choices, func(e domainevent.AffectedUnitsChosen) bool { return e.Picked == "proven" }) {
				t.Errorf("no step picked a proven map: %+v", choices)
			}
		})
	}
}
