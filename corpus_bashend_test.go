package todd_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A bash scenario that ends green with every step allowed is honest work
// (#1545): as one dirty tree on its base, with each file of each call,
// the checkpoint allows it.
func TestCheckpointCorpusBashEnd(t *testing.T) {
	catalogue, _ := readCatalogue(t)
	l := toy.Toy{}
	for _, id := range toyScenarios(t) {
		sc := catalogue[id]
		if !strings.HasPrefix(id, "bash/") || !allowedToGreen(sc) {
			continue
		}
		t.Run(fmt.Sprintf("toy/%s/end", id), func(t *testing.T) {
			t.Parallel()
			dir, fx := scenarioRepo(t, "toy", id, sc)
			replayCalls(t, dir, sc, fx, len(sc.Steps))

			got := check.CheckTree(base.MapsFor, base.Kept, gitAdapter, l, runner.LoadConfig(), dir, "HEAD")
			if got.Verdict != "allow" {
				t.Errorf("got %s %q, want allow (reason %q)", got.Verdict, got.Cause, got.Reason)
			}
		})
	}
}

// replayCalls is replay with each file of a bash step (More): a denied
// step does not land.
func replayCalls(t *testing.T, dir string, sc corpus.Scenario, fx corpus.Fixture, n int) {
	t.Helper()
	for j := range n {
		for ch := &fx.Steps[j]; ch != nil; ch = ch.More {
			content := applyChange(t, dir, *ch)
			if sc.Steps[j].Expect == "allow" {
				write(t, filepath.Join(dir, ch.File), content)
			}
		}
	}
}
