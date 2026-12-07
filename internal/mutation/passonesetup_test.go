package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// passOneSetup gives the helper the listing whose report lists exactly its run's
// mutants — l's whole package, or a diff-mode run's changed lines — and, when
// the mutator selects tests, the tests and limit to run each mutant under. A
// selecting mutator is resolved to the mutator it picks first (#1102).
func TestPassOneSetup(t *testing.T) {
	base := pkgLister{} // listing{base}.Mutation -> base.MutantList
	for _, tc := range []struct {
		name      string
		mutator   lang.Language
		wantArgv  []string
		wantSel   bool
		wantTests []string
		wantLimit time.Duration
	}{
		{"a plain mutator lists l's whole package", pkgLister{}, []string{"mutant-list", "calc"}, false, nil, 0},
		{"a diff lister lists its diff", diffLister{}, []string{"diff-listing"}, false, nil, 0},
		{"a test-selecting run carries its tests and limit", running{Language: pkgLister{}, tests: []string{"TestX"}, limit: 3 * time.Second}, []string{"mutant-list", "calc"}, true, []string{"TestX"}, 3 * time.Second},
		{"a selecting mutator resolves to its pick", selecting{pick: func(string, []string) lang.Language {
			return running{Language: diffLister{}, tests: []string{"TestY"}, limit: time.Second}
		}}, []string{"diff-listing"}, true, []string{"TestY"}, time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listingMut, tests, limit, selected := passOneSetup(base, tc.mutator, "calc", nil)

			argv, _ := listingMut.Mutation("calc", nil)
			if !slices.Equal(argv, tc.wantArgv) {
				t.Errorf("listing argv = %v; want %v", argv, tc.wantArgv)
			}
			if selected != tc.wantSel || !slices.Equal(tests, tc.wantTests) || limit != tc.wantLimit {
				t.Errorf("selection = %v %v %v; want %v %v %v", selected, tests, limit, tc.wantSel, tc.wantTests, tc.wantLimit)
			}
		})
	}
}
