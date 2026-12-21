package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A mutation tool that fails after printing names the tail of its stderr
// too (#948): its reason is there, not on stdout.
func TestReportToolFailsAfterPrinting(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}

	_, problem := Report(toddignore.VCS, toy.Toy{}, scripted{script: "echo out; echo boom >&2; exit 1"}, c, root, ".", nil, nil)

	if want := "the mutation tool failed (exit 1): boom"; problem != want {
		t.Errorf("problem %q, want %q", problem, want)
	}
}
