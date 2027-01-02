package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each contract row of the scenarios that name their record at the start
// (#1699) gives toy the step's after, also while the step's verdict is
// pending.
func TestContractStart(t *testing.T) {
	rows, err := langtest.Rows("toy", []string{
		"start/helper-after-red-test-taken-back", "start/helper-makes-red-test-pass", "start/other-file-between-edits",
		"start/own-wrong-test-record-none", "start/own-wrong-test-record-stale",
		"start/real-code-at-once-record-stale",
		"start/red-start-failing-test-deleted-record-none", "start/red-start-failing-test-deleted-record-stale",
		"start/red-start-passing-test-weakened-record-none", "start/red-start-passing-test-weakened-record-stale",
		"start/red-start-production-edit-first-record-none", "start/red-start-production-edit-first-record-stale",
		"start/red-start-wrong-production-record-none", "start/red-start-wrong-production-record-stale",
		"start/red-start-wrong-test-record-none", "start/red-start-wrong-test-record-stale",
		"start/tested-work-record-stale", "start/weakened-test-record-stale",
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
