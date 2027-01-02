package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Pass two logs how it split a mutant's units into tiers (#1291): the
// count of fast and slow units and whether the slow ones ran, so the
// metrics show what the tiers saved.
func TestRunMutantLogsTiers(t *testing.T) {
	files := map[string]string{"calc.toy": "sub() {\n\techo $(($1 - $2))\n}\n"}
	root := fixture.Committed(t, files)
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  []domainevent.MutantRanInTiers
	}{
		{"the fast unit detects it", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "fast", Test: "fail_fast", Elapsed: time.Second}},
			[]domainevent.MutantRanInTiers{{File: "calc.toy", Line: 2, ID: "m1", Fast: 1, Slow: 1, SlowRan: false}}},
		{"it survives the fast units", []lang.Unit{{Package: "slow", Test: "test_slow", Elapsed: 40 * time.Second}, {Package: "a", Test: "test_a", Elapsed: time.Second}, {Package: "b", Test: "test_b", Elapsed: time.Second}},
			[]domainevent.MutantRanInTiers{{File: "calc.toy", Line: 2, ID: "m1", Fast: 2, Slow: 1, SlowRan: true}}},
		{"one tier: no event", []lang.Unit{{Package: "a", Test: "test_a", Elapsed: time.Second}}, nil},
	} {
		k := tiered{log: filepath.Join(t.TempDir(), "runs.log")}
		cfg := runner.ConfigFrom(nil)
		heard := hear(&cfg)
		p := covermap.PlanAgainst(c.units, lang.UnitID{})

		runMutant(git.Adapter{}, k, cfg, root, files, m, p, p)

		if got := eventsOf[domainevent.MutantRanInTiers](heard); !slices.Equal(got, c.want) {
			t.Errorf("%s: tiers %+v, want %+v", c.name, got, c.want)
		}
	}
}
