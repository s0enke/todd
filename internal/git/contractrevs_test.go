package git

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The real repository of each Revs row has the row's commits and no other:
// git is asked for each one, whatever the state says (#1816).
func TestRevsContract(t *testing.T) {
	for _, r := range vcstest.RevsRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			revs := vcstest.Revs{Head: output(dir, "rev-parse", "--verify", "-q", "HEAD"), Earlier: output(dir, "rev-parse", "--verify", "-q", "HEAD~1")}
			if err := r.Check(revs); err != nil {
				t.Error(err)
			}
		})
	}
}
