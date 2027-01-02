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
		"outside/removal-after-test-add", "outside/removal-breaks-added-test", "outside/stub-written-outside",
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
