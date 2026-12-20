package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// serialScenarios are the scenarios whose Bash steps take the tree route,
// where bracket.Store.WithBase sets GIT_ALTERNATE_OBJECT_DIRECTORIES for
// the whole process. In production a hook is one process per call; here a
// parallel scenario's git would see the foreign alternates (#1568: its git
// add skipped an object the other store held). So they run one after the
// other, with no other scenario running, until #1571 gives git the store's
// objects per command. TestCorpus skips them.
var serialScenarios = []string{"bash/test-and-code-bundle", "bash/multi-file-refactor", "commit/reader-and-data-file-changed-after-green"}

func TestCorpusSerial(t *testing.T) {
	catalogue, _ := readCatalogue(t)
	for _, id := range serialScenarios {
		t.Run("toy/"+id, func(t *testing.T) {
			runScenario(t, toy.Toy{}, "toy", id, catalogue[id])
		})
	}
}
