package mutation

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A mutant that no test caught runs against its own changed and new tests at
// its own limits (#2135). With a test that the map does not know, or if it has
// none of its own, it has the run's limits. Any other mutant stays as it is.
func TestNarrowed(t *testing.T) {
	all := map[string]bool{"TestOld": true, "TestNew": true, "TestTable": true}
	noNew := map[string]bool{"TestOld": true, "TestTable": true}
	atRunLimits := func(tests ...string) lang.PassOneMutant {
		return lang.PassOneMutant{Mutant: lang.Mutant{ID: "open"}, Tests: tests}
	}
	sp := spared{only: map[string][]string{"open": {"TestNew", "TestTable"}}}
	planned := func(id string, tests ...string) lang.PassOneMutant {
		return lang.PassOneMutant{Mutant: lang.Mutant{ID: id}, Tests: tests, Limit: time.Second, CPULimit: time.Minute}
	}
	for _, tc := range []struct {
		name     string
		mapped   map[string]bool
		pm, want lang.PassOneMutant
	}{
		{"own new test", all, planned("open", "TestOld", "TestNew"), planned("open", "TestNew")},
		{"own data set of a changed test", all, planned("open", "TestTable/a", "TestOld"), planned("open", "TestTable/a")},
		{"no own one", all, planned("open", "TestOld"), atRunLimits("TestNew", "TestTable")},
		{"a new test that the map does not know", noNew, planned("open", "TestTable", "TestOld"), atRunLimits("TestTable", "TestNew")},
		{"only a new test that the map does not know", noNew, planned("open", "TestOld"), atRunLimits("TestNew")},
		{"no map", nil, planned("open", "TestOld", "TestNew", "TestTable"), planned("open", "TestNew", "TestTable")},
		{"another mutant", noNew, planned("other", "TestOld", "TestNew"), planned("other", "TestOld", "TestNew")},
	} {
		if got := sp.narrowed(tc.pm, tc.mapped); !reflect.DeepEqual(got, tc.want) {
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
