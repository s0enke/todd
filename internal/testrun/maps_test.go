package testrun

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// answering answers each question with a and keeps the last one.
type answering struct {
	a     MapA
	asked MapQ
}

func (m *answering) Map(q MapQ) MapA {
	m.asked = q
	return m.a
}

// UnitsMap asks for the map of root with files set and no unit beside it,
// and gives the answer's map and problem.
func TestUnitsMapAsksForTheTree(t *testing.T) {
	files := map[string]string{"calc.toy": "add"}
	want := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestAdd"}}}
	m := &answering{a: MapA{Map: want, Problem: "no map"}}

	got, problem := UnitsMap(m, "/root", files)

	if !reflect.DeepEqual(got, want) || problem != "no map" {
		t.Errorf("map %v, problem %q; want %v, %q", got, problem, want, "no map")
	}
	if q := (MapQ{Root: "/root", Files: files}); !reflect.DeepEqual(m.asked, q) {
		t.Errorf("asked %+v, want %+v", m.asked, q)
	}
}
