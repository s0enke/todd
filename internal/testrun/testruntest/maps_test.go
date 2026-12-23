package testruntest

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// Maps gives its one answer to each question and keeps the questions in
// their order.
func TestMapsAnswersAndKeepsTheQuestions(t *testing.T) {
	want := testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestAdd"}}}, TimedOut: true, Problem: "no map"}
	m := &Maps{A: want}
	asked := []testrun.MapQ{{Root: "/one"}, {Root: "/two", All: true}}

	for _, q := range asked {
		if got := m.Map(q); !reflect.DeepEqual(got, want) {
			t.Errorf("answer to %+v = %+v, want %+v", q, got, want)
		}
	}

	if !reflect.DeepEqual(m.Asked, asked) {
		t.Errorf("asked %+v, want %+v", m.Asked, asked)
	}
}
