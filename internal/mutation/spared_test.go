package mutation

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant that no test caught runs against its own changed and new tests at
// its own limits, or, if it has none, against all of them at the run's limits
// (#2135). Any other mutant stays as it is.
func TestNarrowed(t *testing.T) {
	sp := spared{only: map[string][]string{"open": {"TestNew", "TestTable"}}}
	planned := func(id string, tests ...string) lang.PassOneMutant {
		return lang.PassOneMutant{Mutant: lang.Mutant{ID: id}, Tests: tests, Limit: time.Second, CPULimit: time.Minute}
	}
	for _, tc := range []struct {
		name     string
		pm, want lang.PassOneMutant
	}{
		{"own new test", planned("open", "TestOld", "TestNew"), planned("open", "TestNew")},
		{"own data set of a changed test", planned("open", "TestTable/a", "TestOld"), planned("open", "TestTable/a")},
		{"no own one", planned("open", "TestOld"), lang.PassOneMutant{Mutant: lang.Mutant{ID: "open"}, Tests: []string{"TestNew", "TestTable"}}},
		{"another mutant", planned("other", "TestOld", "TestNew"), planned("other", "TestOld", "TestNew")},
	} {
		if got := sp.narrowed(tc.pm); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// A run that is spared something has another store key than a whole run and
// than a run that is spared something else (#2135).
func TestSparedKey(t *testing.T) {
	if got := (spared{}).key(); got != nil {
		t.Errorf("a whole run has the key part %q, want none", got)
	}
	kept := spared{kept: map[string]bool{"a": true}}
	only := spared{only: map[string][]string{"a": {"TestNew"}}}
	if len(kept.key()) != 1 || len(only.key()) != 1 || slices.Equal(kept.key(), only.key()) {
		t.Errorf("keys %q and %q, want two that differ", kept.key(), only.key())
	}
}
