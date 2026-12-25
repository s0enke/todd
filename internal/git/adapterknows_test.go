package git

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Knows says the repo that holds root has the revision rev (#1670).
func TestAdapterKnowsARevOfTheRepo(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})
	for rev, want := range map[string]bool{"HEAD": true, "no-such-rev": false} {
		if got := (Adapter{}).Knows(root, rev); got != want {
			t.Errorf("Knows(%q) = %v, want %v", rev, got, want)
		}
	}
}
