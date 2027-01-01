package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each contract row of the scenarios in which a new failing test breaks
// another test (#2359) gives toy the step's after.
func TestContractBreaksAnotherTest(t *testing.T) {
	rows, err := langtest.Rows("toy", []string{
		"red/new-test-with-helper-breaks-another-test", "red/new-test-after-helper-breaks-another-test",
		"red/new-test-breaks-test-of-package-with-changed-helper",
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
