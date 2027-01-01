package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each contract row of the scenarios in which a test edit ends red and no
// package has to run as a whole (#2361) gives toy the step's after.
func TestContractRedAtOnce(t *testing.T) {
	rows, err := langtest.Rows("toy", []string{"red/second-failing-test", "red/new-failing-row", "red/new-failing-test-file"})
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
