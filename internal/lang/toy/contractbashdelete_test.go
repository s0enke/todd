package toy

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/langtest"
)

// Each contract row of the deletion of a comments-only file (#1713) gives
// toy the step's after.
func TestContractBashDelete(t *testing.T) {
	rows, err := langtest.Rows("toy", []string{"bash/delete-comments-only-file"})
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
