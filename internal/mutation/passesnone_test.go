package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// passesNoneLang is toy: PassesNone asks nothing of the language.
type passesNoneLang struct{ toy.Toy }

// A selection passes none exactly when its passing units are given and
// empty (#1028, #1362): nil is every unit, not none.
func TestSelectionPassesNone(t *testing.T) {
	for _, tc := range []struct {
		name    string
		passing []lang.UnitID
		want    bool
	}{
		{"nil: every unit", nil, false},
		{"empty: none", []lang.UnitID{}, true},
		{"one unit", []lang.UnitID{{".", "test_add"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), passesNoneLang{}, runner.Config{}, t.TempDir(), nil, SelectionFacts{Passing: tc.passing})
			if got := s.PassesNone(); got != tc.want {
				t.Errorf("PassesNone() = %v, want %v", got, tc.want)
			}
		})
	}
}
