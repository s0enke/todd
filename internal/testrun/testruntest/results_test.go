package testruntest

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Results gives its one answer to each question about units and keeps the
// questions in their order.
func TestResultsAnswersAndKeepsTheQuestions(t *testing.T) {
	want := testrun.UnitsA{Result: lang.Amber, Cause: "timeout", Results: map[lang.UnitID]bool{{"p", "TestAdd"}: true}, Problem: "no run"}
	r := &Results{A: want}
	asked := []testrun.UnitsQ{{Root: "/one"}, {Root: "/two", Dir: "/copy", Timed: true}}

	for _, q := range asked {
		if got := r.Units(q); !reflect.DeepEqual(got, want) {
			t.Errorf("answer to %+v = %+v, want %+v", q, got, want)
		}
	}

	if !reflect.DeepEqual(r.Asked, asked) {
		t.Errorf("asked %+v, want %+v", r.Asked, asked)
	}
}
