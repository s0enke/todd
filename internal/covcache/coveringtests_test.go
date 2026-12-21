package covcache

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The covering tests of a line (Q102): its own covering units; for a line
// with none, the covering units of the lines standing for it, each unit
// once, asked of the adapter once. A line it answers with no lines is
// ignored; a line it leaves out has none, as before (#852).
func TestCoveringTests(t *testing.T) {
	unit := func(test string, line int) lang.Unit {
		return lang.Unit{Package: "p", Test: test, Ran: []lang.Block{{File: "p.go", From: line, To: line}}}
	}
	cov := lang.CoverageMap{Units: []lang.Unit{unit("TestOwn", 10), {Package: "p", Test: "TestUse", Ran: []lang.Block{{File: "p.go", From: 20, To: 21}}}}}
	own, decl, untestedUse, unused, executable := lang.Line{File: "p.go", Line: 10}, lang.Line{File: "p.go", Line: 3}, lang.Line{File: "p.go", Line: 4}, lang.Line{File: "p.go", Line: 5}, lang.Line{File: "p.go", Line: 30}
	var asked [][]lang.Line
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		asked = append(asked, lines)
		return map[lang.Line]lang.Stand{decl: {Lines: []lang.Line{{File: "p.go", Line: 20}, {File: "p.go", Line: 21}}}, untestedUse: {Lines: []lang.Line{{File: "p.go", Line: 40}}}, unused: {}}, nil
	}

	got, ignored, err := covermap.CoveringTests(cov, []lang.Line{own, decl, untestedUse, unused, executable}, standing)

	tests := map[lang.Line][]string{}
	for l, units := range got {
		for _, u := range units {
			tests[l] = append(tests[l], u.Test)
		}
	}
	want := map[lang.Line][]string{own: {"TestOwn"}, decl: {"TestUse"}}
	if err != nil || !maps.EqualFunc(tests, want, slices.Equal) {
		t.Errorf("covering tests %v (%v), want %v", tests, err, want)
	}
	if !maps.Equal(ignored, map[lang.Line]bool{unused: true}) {
		t.Errorf("ignored %v, want only %v", ignored, unused)
	}
	if wantAsked := [][]lang.Line{{decl, untestedUse, unused, executable}}; !slices.EqualFunc(asked, wantAsked, slices.Equal) {
		t.Errorf("asked %v, want once for the lines without covering units %v", asked, wantAsked)
	}
}

// A language with no answer (no standing func) keeps today's lookup: a
// line's own covering units, none ignored.
func TestCoveringTestsWithoutAnswer(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestOwn", Ran: []lang.Block{{File: "p.go", From: 10, To: 10}}}}}
	decl := lang.Line{File: "p.go", Line: 3}

	got, ignored, err := covermap.CoveringTests(cov, []lang.Line{decl}, nil)

	if err != nil || len(got[decl]) != 0 || len(ignored) != 0 {
		t.Errorf("got %v, ignored %v (%v), want no units and none ignored", got, ignored, err)
	}
}
