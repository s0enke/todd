package testruntest

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// MapOf is a port that answers each question with the map it is given, and
// without a problem.
func TestMapOfAnswersWithTheMap(t *testing.T) {
	cov := lang.CoverageMap{Packages: map[string]string{"p": "p"}, Units: []lang.Unit{{Package: "p", Test: "TestAdd"}}}
	m := MapOf(cov)

	for _, q := range []testrun.MapQ{{Root: "/one"}, {Root: "/two", All: true}} {
		if got, want := m.Map(q), (testrun.MapA{Map: cov}); !reflect.DeepEqual(got, want) {
			t.Errorf("answer to %+v = %+v, want %+v", q, got, want)
		}
	}
}
