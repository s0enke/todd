package runner

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A run of units starts unless the check's deadline has passed (#330):
// without a deadline or before it, the tests run; past it, the run is a
// problem.
func TestUnitsRunDeadline(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	units := []lang.Unit{{Package: ".", Test: "test_add"}}
	for name, c := range map[string]struct {
		until time.Time
		ran   bool
	}{
		"no deadline": {time.Time{}, true},
		"before it":   {time.Now().Add(time.Hour), true},
		"past it":     {time.Now().Add(-time.Second), false},
	} {
		cfg := LoadConfig()
		cfg.TestTimeout, cfg.Until = 60*time.Second, c.until

		r, _, _, problem := UnitsRunBy(git.Adapter{}, toy.Toy{}, cfg, root, nil, units)

		if ran := r == lang.Green && problem == ""; ran != c.ran {
			t.Errorf("%s: result %v, problem %q; want a run: %v", name, r, problem, c.ran)
		}
	}
}
