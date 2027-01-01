package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The report names the top-level test that caught a mutant, and a run may
// choose only some data sets of it (#2134). The answer holds while the chosen
// data sets of that test are the same and unchanged: nobody knows which of
// them caught the mutant.
func TestHoldsNamedByDataSet(t *testing.T) {
	a := answer{
		Tests:   map[string]string{"TestX/a": "1", "TestX/b": "1", "TestXY": "2"},
		Mutants: []detection{{Mutant: lang.Mutant{ID: "m"}, Detected: true, Test: "TestX"}},
	}
	for _, tc := range []struct {
		name string
		now  map[string]string
		want bool
	}{
		{"the same", map[string]string{"TestX/a": "1", "TestX/b": "1", "TestXY": "2"}, true},
		{"another test changed", map[string]string{"TestX/a": "1", "TestX/b": "1", "TestXY": "3"}, true},
		{"the test changed", map[string]string{"TestX/a": "4", "TestX/b": "4", "TestXY": "2"}, false},
		{"one data set less", map[string]string{"TestX/a": "1", "TestXY": "2"}, false},
		{"one data set more", map[string]string{"TestX/a": "1", "TestX/b": "1", "TestX/c": "1", "TestXY": "2"}, false},
		{"the whole test", map[string]string{"TestX": "1", "TestXY": "2"}, false},
		{"none of the test", map[string]string{"TestXY": "2"}, false},
	} {
		if got := (under{tests: tc.now}).holds(a); got != tc.want {
			t.Errorf("%s: holds %v, want %v", tc.name, got, tc.want)
		}
	}
	a.Tests = map[string]string{"TestXY": "2"}
	if (under{tests: map[string]string{"TestXY": "2"}}).holds(a) {
		t.Error("the run did not choose the named test: holds, want not")
	}
}
