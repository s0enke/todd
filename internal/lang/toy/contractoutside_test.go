package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each contract row of the scenarios with an outside step (#1922) gives toy
// the step's after. The outside step has no row: its change is in the tree of
// the rows after it.
func TestContractOutside(t *testing.T) {
	rows, err := langtest.Rows("toy", []string{
		"outside/all-tests-removed", "outside/comment-only", "outside/failure-cause-gone", "outside/file-that-is-not-code",
		"outside/own-wrong-test-stashed-record-none", "outside/own-wrong-test-stashed-record-stale",
		"outside/own-wrong-test-taken-back", "outside/passing-test-gutted", "outside/passing-test-removed",
		"outside/real-code-after-amber", "outside/red-start-from-outside-record-none", "outside/red-start-from-outside-record-stale",
		"outside/removal-after-test-add", "outside/removal-breaks-added-test",
		"outside/stub-written-outside", "outside/tested-change-in-two-files", "outside/tested-code-of-others",
		"outside/untested-code", "outside/untested-code-then-cycle", "outside/untested-helper-called",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			if err := r.Check(Toy{}, t.TempDir(), nil); err != nil {
				t.Error(err)
			}
		})
	}
}
