package git

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The ids of each Revs row's real repository are of the row's commits
// (#1816).
func TestRevsContract(t *testing.T) {
	for _, r := range vcstest.RevsRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.Check(revsOf(t, repoOf(t, r.State), r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}
