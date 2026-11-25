package cycle

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A changed line outside any statement counts as unrun when it declares
// something whose uses no test ran (Q102, #853): run when a unit ran a
// use, not counted when nothing uses it or it declares nothing. The answer
// is asked only for such lines, and only when no changed statement is
// unrun already: the deny stands either way. In a file a copy may run
// unseen, every changed line counts so, a statement too (Q105, #920).
func TestUnrunThrough(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\n# a declaration" // its last line: a new file's lines count to it
	at := func(n int) lang.Line { return lang.Line{File: "calc.toy", Line: n} }
	ran := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}}}}
	answer := func(a map[lang.Line]lang.Stand) func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return func([]lang.Line) (map[lang.Line]lang.Stand, error) { return a, nil }
	}
	never := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		t.Error("asked the standing answer")
		return nil, nil
	}
	for _, tc := range []struct {
		name     string
		changed  map[int]bool
		cov      lang.CoverageMap
		standing func([]lang.Line) (map[lang.Line]lang.Stand, error)
		want     []string
		problem  bool
	}{
		{"a use a test ran", map[int]bool{4: true}, ran, answer(map[lang.Line]lang.Stand{at(4): {Lines: []lang.Line{at(2)}}}), nil, false},
		{"uses no test ran", map[int]bool{4: true}, ran, answer(map[lang.Line]lang.Stand{at(4): {Lines: []lang.Line{at(9)}}}), []string{"calc.toy:4"}, false},
		{"nothing uses it", map[int]bool{4: true}, ran, answer(map[lang.Line]lang.Stand{at(4): {}}), nil, false},
		{"no declaration", map[int]bool{4: true}, ran, answer(map[lang.Line]lang.Stand{}), nil, false},
		{"only statements", map[int]bool{2: true}, ran, never, nil, false},
		{"a statement unrun already", map[int]bool{2: true, 4: true}, lang.CoverageMap{}, never, []string{"calc.toy:2"}, false},
		{"an unseen file: a statement too, through standing", map[int]bool{2: true}, lang.CoverageMap{Unseen: []string{"calc.toy"}}, answer(map[lang.Line]lang.Stand{at(2): {Lines: []lang.Line{at(9)}}}), []string{"calc.toy:2"}, false},
		{"a new file", nil, ran, answer(map[lang.Line]lang.Stand{at(4): {Lines: []lang.Line{at(9)}}}), []string{"calc.toy:4"}, false},
		{"no answer", map[int]bool{4: true}, ran, func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, errors.New("boom") }, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := Scope{Lines: map[string]map[int]bool{"calc.toy": tc.changed}}

			got, problem := UnrunThrough(toy.Toy{}, scope, tc.cov, map[string]string{"calc.toy": calc}, tc.standing)

			if !slices.Equal(got, tc.want) || (problem != "") != tc.problem {
				t.Errorf("got %v, problem %q; want %v, a problem %v", got, problem, tc.want, tc.problem)
			}
		})
	}
}
