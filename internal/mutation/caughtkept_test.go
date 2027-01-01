package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant whose own run is stored takes that outcome in place of a run in
// pass one (#1739). The store is asked once for it, and its one line is a hit
// (#1595). If the check may not take the stored run, the mutant joins pass one
// with the others, and its verdict is the same: in the tree of another root
// (#1295, #2061), and in a confirmation run (Q89).
func TestCaughtKeepsTheStoredOutcomeOfAMutant(t *testing.T) {
	root, other, c := caughtInRoot(t), caughtInRoot(t), caughtStoreConfig(t)
	c.PassOne = false
	mutants := []lang.Mutant{caughtInMutant("m")}
	check := func() *runner.OutcomeCache { return &runner.OutcomeCache{Lang: fingerprinted{}, Root: root} }
	c.Outcomes = check()
	if caught, problem := Caught(git.Adapter{}, newCaughtPassOne(""), c, nil, root, nil, mutants, wholeKeyUnits); problem != "" || !slices.Equal(caught, []bool{true}) {
		t.Fatalf("the check that stores: caught %v, problem %q; want [true]", caught, problem)
	}
	c.PassOne = true
	for _, tc := range []struct {
		name, in string
		confirm  bool
		helper   int // the runs of pass one
		settled  int
		stored   int
		hits     []string
	}{
		{"the root of the check", root, false, 0, 0, 1, []string{"mutant"}},
		{"another root", other, false, 1, 1, 0, nil},
		{"a confirmation run", root, true, 1, 1, 0, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := c
			c.Outcomes, c.Confirm, c.Metrics = check(), tc.confirm, filepath.Join(t.TempDir(), "metrics.jsonl")
			l := newCaughtPassOne("printf 'k m\\n' > report")

			caught, settled, stored, problem := CaughtCounted(git.Adapter{}, l, c, map[string]string{".": "."}, tc.in, nil, mutants, wholeKeyUnits)

			if problem != "" || !slices.Equal(caught, []bool{true}) || settled != tc.settled || stored != tc.stored {
				t.Errorf("caught %v, settled %d, stored %d, problem %q; want [true], %d, %d", caught, settled, stored, problem, tc.settled, tc.stored)
			}
			if len(*l.runs) != tc.helper {
				t.Errorf("%d runs of pass one, want %d", len(*l.runs), tc.helper)
			}
			if hits := storeHits(t, c.Metrics); !slices.Equal(hits, tc.hits) {
				t.Errorf("hits of the stores %q, want %q", hits, tc.hits)
			}
			if n, _ := c.Outcomes.Lookups(); tc.stored == 1 && n != 1 {
				t.Errorf("%d lookups in the store, want 1", n)
			}
		})
	}
}
