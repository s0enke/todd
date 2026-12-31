package todd_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// Each scenario of the proven maps (#1770, Q140) picks its affected tests
// against a proven map on at least one step, by the log's fields: one that
// always asks the last green's map would pin nothing of the reuse. The ids
// are the catalogue's, so one without a toy fixture fails its subtest.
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
			log := filepath.Join(t.TempDir(), "metrics")
			t.Setenv("TODD_METRICS", log)
			runScenario(t, toy.Toy{}, "toy", id, readScenario(t, id))
			lines := provenLines(t, log)
			if !slices.ContainsFunc(lines, func(l provenLine) bool { return l.Picked == "proven" }) {
				t.Errorf("no step picked a proven map: %+v", lines)
			}
		})
	}
}
