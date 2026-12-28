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
		{"no own one, and a new test that the map does not know", noNew, planned("open", "TestOld"), atRunLimits("TestNew", "TestTable")},
		{"no map", nil, planned("open", "TestOld", "TestNew", "TestTable"), planned("open", "TestNew", "TestTable")},
		{"another mutant", noNew, planned("other", "TestOld", "TestNew"), planned("other", "TestOld", "TestNew")},
	} {
		if got := sp.narrowed(tc.pm, tc.mapped); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// Two data sets of one test are two tests (#2135): a mutant runs against the
// new one only, also where its plan has only the old one.
func TestNarrowedTellsDataSetsApart(t *testing.T) {
	mapped := map[string]bool{"TestTable": true, "TestTable/a": true, "TestTable/b": true}
	sp := spared{only: map[string][]string{"open": {"TestTable/b"}}}
	for _, planned := range [][]string{{"TestTable/a", "TestTable/b"}, {"TestTable/a"}} {
		pm := lang.PassOneMutant{Mutant: lang.Mutant{ID: "open"}, Tests: planned}
		if got := sp.narrowed(pm, mapped).Tests; !slices.Equal(got, []string{"TestTable/b"}) {
			t.Errorf("planned %q: runs %q, want TestTable/b", planned, got)
		}
	}
	whole := lang.PassOneMutant{Mutant: lang.Mutant{ID: "open"}, Tests: []string{"TestTable"}}
	if got := sp.narrowed(whole, mapped).Tests; !slices.Equal(got, []string{"TestTable"}) {
		t.Errorf("planned TestTable: runs %q, want TestTable, which has the new data set", got)
	}
}

// A test and one of its data sets are the same test, two data sets are not
// (#2135).
func TestSameTest(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"TestTable/a", "TestTable/a", true},
		{"TestTable", "TestTable/a", true},
		{"TestTable/a", "TestTable", true},
		{"TestTable/a", "TestTable/b", false},
	} {
		if got := sameTest(tc.a, tc.b); got != tc.want {
			t.Errorf("%s and %s: %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
}

// A mutant is spared tests only if the run has each test that it needs
// (#2135): the run checked no other test without a mutant, and its limits
// are not for one. A run without a list has every test.
func TestSparedWithin(t *testing.T) {
	sp := spared{
		kept: map[string]bool{"kept": true},
		only: map[string][]string{"in": {"TestNew"}, "out": {"TestNew", "TestSlow"}},
	}
	want := spared{kept: sp.kept, only: map[string][]string{"in": {"TestNew"}}}
	if got := sp.within([]string{"TestOld", "TestNew"}); !reflect.DeepEqual(got, want) {
		t.Errorf("a run of TestOld and TestNew: %v, want %v", got, want)
	}
	if got := sp.within(nil); !reflect.DeepEqual(got, sp) {
		t.Errorf("a run of every test: %v, want %v", got, sp)
	}
}

// A mutant keeps only the planned tests that the run has, at its limits; with
// none left, it has the tests and the limits of the run (#2135). A test of the
// run has its data sets.
func TestInRun(t *testing.T) {
	planned := func(tests ...string) lang.PassOneMutant {
		return lang.PassOneMutant{Tests: tests, Limit: time.Second, CPULimit: time.Minute}
	}
	run := []string{"TestOld", "TestTable"}
	for _, tc := range []struct {
		name     string
		tests    []string
		pm, want lang.PassOneMutant
	}{
		{"one outside", run, planned("TestOld", "TestSlow"), planned("TestOld")},
		{"a data set of a test of the run", run, planned("TestTable/a"), planned("TestTable/a")},
		{"a data set that the run names", []string{"TestTable/a"}, planned("TestTable/a"), planned("TestTable/a")},
		{"all outside", run, planned("TestSlow"), lang.PassOneMutant{Tests: run}},
		{"a run of every test", nil, planned("TestSlow"), planned("TestSlow")},
	} {
		if got := inRun(tc.pm, tc.tests); !reflect.DeepEqual(got, tc.want) {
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
