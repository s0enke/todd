package base

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// printsThenFails is toy whose listing prints a mark and exits 1.
type printsThenFails struct{ toy.Toy }

func (printsThenFails) DepsCommand() []string {
	return []string{"sh", "-c", `printf 'testing\thelper/h.toy\n'; exit 1`}
}

// A listing that exits non-zero failed, whatever it printed (roborev 2869):
// no deps, so a map's reader lists again.
func TestDepsOfAListingThatExitsNonZero(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root, m := vcstest.Committed(t, map[string]string{"calc.toy": add})

	d, marks := deps(m, printsThenFails{}, runner.LoadConfig(), root, nil)

	if d != nil || marks != nil {
		t.Errorf("deps %v, marks %v; want none", d, marks)
	}
}
