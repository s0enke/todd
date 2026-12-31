package testruntest

import (
	"testing"

	"github.com/s0enke/todd/internal/testrun"
)

// The in-memory store gives each row of the contract its answers (#1726).
func TestKeptMapsContract(t *testing.T) {
	store := func(project string) testrun.KeptMaps { return &KeptMaps{Project: project} }
	for _, r := range KeptRows {
		t.Run(r.Name, func(t *testing.T) {
			if err := r.CheckNew(store, "/a", "/b"); err != nil {
				t.Error(err)
			}
		})
	}
}
