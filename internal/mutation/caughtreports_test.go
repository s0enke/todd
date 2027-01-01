package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Two checks of a weakened test: the pass one of each asks once for the report
// of each package that it runs (#1596), and the helper starts only without a
// stored one. A report with an open timeout is not stored.
func TestCaughtAsksOnceForTheReportOfAPackage(t *testing.T) {
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	for name, tc := range map[string]struct {
		script string
		runs   int // of the helper
		asked  []string
	}{
		"stored":          {"printf 'k m1\\ns m2\\n' > report", 1, []string{"miss .", "hit ."}},
		"an open timeout": {"printf 'k m1\\nu m1\\ns m2\\n' > report", 2, []string{"miss .", "miss ."}},
	} {
		t.Run(name, func(t *testing.T) {
			root := caughtInRoot(t)
			c := caughtStoreConfig(t)
			var heard domaineventtest.Memory
			c.Events = &heard
			l := unconfirmedPassOne{newCaughtPassOne(tc.script)}

			for range 2 {
				c.Outcomes = &runner.OutcomeCache{Lang: fingerprinted{}, Root: root}
				got, problem := caughtWithCPU(git.Adapter{}, l, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(m lang.Mutant) []lang.Unit { return units[m.ID] })
				if problem != "" || !slices.Equal(got, []bool{true, false}) {
					t.Errorf("caught %v, problem %q; want [true false]", got, problem)
				}
			}

			var asked []string
			for _, e := range heard.Events() {
				switch e := e.(type) {
				case domainevent.StoreHitOfPackage:
					asked = append(asked, "hit "+e.Package)
				case domainevent.StoreMissOfPackage:
					asked = append(asked, "miss "+e.Package)
				}
			}
			if !slices.Equal(asked, tc.asked) || len(*l.runs) != tc.runs {
				t.Errorf("asked %q with %d helper runs; want %q and %d", asked, len(*l.runs), tc.asked, tc.runs)
			}
		})
	}
}
