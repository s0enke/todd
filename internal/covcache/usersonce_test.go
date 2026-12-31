package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// The users of lines are each unit one time, in its first place (#1964): a
// unit that covers several lines standing for them, and one that a stand
// also names. A line many units run has many uses: with the repeats the
// list grew to 4,223,455 entries for 2,385 units.
func TestUsersOfEachUnitOnce(t *testing.T) {
	line := func(n int) lang.Line { return lang.Line{File: "calc.go", Line: n} }
	stands := map[lang.Line]lang.Stand{
		line(11): {Lines: []lang.Line{line(8), line(9)}},
		line(12): {Lines: []lang.Line{line(4), line(8)}, Tests: []lang.Unit{{Package: "calc", Test: "TestSub"}}},
	}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { return stands, nil }
	m := cached().Map
	m.Units[1].Ran = []lang.Block{{File: "calc.go", From: 8, To: 9}} // TestSub ran two lines

	users, err := staleness.UsersOf(m, []lang.Line{line(11), line(12)}, standing)

	var got []string
	for _, u := range users {
		got = append(got, u.Test)
	}
	if want := []string{"TestSub", "TestAdd"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("users %v (%v), want %v", got, err, want)
	}
}
