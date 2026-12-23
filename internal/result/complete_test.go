package result

import (
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A run is complete if it has a result at all and one for each test asked
// for by name, also as a data set of it (Q140). A package asked for whole
// may have none, as all its tests may be gone.
func TestComplete(t *testing.T) {
	add, tab, other := lang.Unit{Package: ".", Test: "test_add"}, lang.Unit{Package: ".", Test: "test_tab"}, lang.Unit{Package: "other"}
	for _, c := range []struct {
		name       string
		units, ran []lang.Unit
		want       bool
	}{
		{"no result at all", []lang.Unit{other}, nil, false},
		{"a named test without one", []lang.Unit{add, tab}, []lang.Unit{add}, false},
		{"a named test of another package", []lang.Unit{add}, []lang.Unit{{Package: "other", Test: "test_add"}}, false},
		{"a data set of a named test", []lang.Unit{tab}, []lang.Unit{{Package: ".", Test: "test_tab/a"}}, true},
		{"a whole package without one", []lang.Unit{add, other}, []lang.Unit{add}, true},
		{"every test", nil, []lang.Unit{add}, true},
	} {
		if got := complete(c.units, c.ran); got != c.want {
			t.Errorf("%s: complete %v, want %v", c.name, got, c.want)
		}
	}
}
