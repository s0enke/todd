package git

import (
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// The Git adapter gives each ChangedBetween row real git's answer (#978).
func TestChangedBetweenContract(t *testing.T) {
	for _, r := range vcstest.ChangedBetweenRows {
		t.Run(r.Name, func(t *testing.T) {
			dir := repoOf(t, r.State)
			if err := r.Check(Adapter{}, dir, revsOf(t, dir, r.State)); err != nil {
				t.Error(err)
			}
		})
	}
}
