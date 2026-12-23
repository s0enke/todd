package result

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// A listing that exits non-zero or times out after some output is a part of
// the package links: it counts as none.
func TestDepsListedOfACutListing(t *testing.T) {
	for _, c := range []struct {
		name     string
		exit     int
		timedOut bool
	}{{"exits non-zero", 1, false}, {"times out", 0, true}} {
		t.Run(c.name, func(t *testing.T) {
			deps, tests := depsListed(toy.Toy{}, func() ([]byte, int, bool, error) {
				return []byte("built\tfixture/seed.toy\ntesting\tfixture/seed.toy\n"), c.exit, c.timedOut, nil
			})

			if deps != nil || tests != nil {
				t.Errorf("got %v and %q, want none", deps, tests)
			}
		})
	}
}
