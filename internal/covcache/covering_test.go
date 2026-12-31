package covcache

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

func TestCovering(t *testing.T) {
	ran := lang.Unit{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}
	failed := lang.Unit{Package: "calc", Test: "TestBoom", Failed: true}
	for _, c := range []struct {
		name string
		m    lang.Mutant
		want []string
	}{
		{"first line of a block", lang.Mutant{File: "calc.go", Line: 3}, []string{"TestAdd", "TestBoom"}},
		{"last line of a block", lang.Mutant{File: "calc.go", Line: 5}, []string{"TestAdd", "TestBoom"}},
		{"line above", lang.Mutant{File: "calc.go", Line: 2}, []string{"TestBoom"}},
		{"line below", lang.Mutant{File: "calc.go", Line: 6}, []string{"TestBoom"}},
		{"other file, same line", lang.Mutant{File: "sub.go", Line: 4}, []string{"TestBoom"}},
		{"same file, other spelling", lang.Mutant{File: "./calc.go", Line: 4}, []string{"TestAdd", "TestBoom"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, u := range covermap.Covering([]lang.Unit{ran, failed}, c.m) {
				got = append(got, u.Test)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// A changed line counts by its statement's start line; a start line no unit
// ran is unrun, once, in order (#260). Lines outside statements never are.
func TestUnrun(t *testing.T) {
	units := []lang.Unit{{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}}
	stmts := map[int]int{3: 3, 4: 3, 7: 7, 8: 8, 9: 8, 12: 12}
	for _, c := range []struct {
		name    string
		changed map[int]bool
		want    []int
	}{
		{"covered statement, line after its start", map[int]bool{4: true}, nil},
		{"line outside statements", map[int]bool{6: true}, nil},
		{"unrun statements, one over two lines", map[int]bool{4: true, 6: true, 7: true, 8: true, 9: true}, []int{7, 8}},
		{"new file: every statement", nil, []int{7, 8, 12}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := covermap.Unrun(units, "./calc.go", c.changed, stmts); !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// A mutant meets the units that ran its line, also in a file a copy may
// run unseen (Q105, #920); the unit that last detected it runs first,
// alone (#118, #230, Q68).
func TestPlanFor(t *testing.T) {
	add := lang.Unit{Package: "calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}
	sub := lang.Unit{Package: "calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}}
	mul := lang.Unit{Package: "calc", Test: "TestMul", Ran: []lang.Block{{File: "mul.go", From: 1, To: 9}}}
	page := lang.Unit{Package: "calc", Test: "TestPage", Ran: []lang.Block{{File: "web/page.html", From: 2, To: 2}}}
	cov := lang.CoverageMap{Units: []lang.Unit{add, sub, mul, page}, Unseen: []string{"web/page.html"}}
	show := func(us []lang.Unit) string { // nil: all tests
		if us == nil {
			return "nil"
		}
		var names []string
		for _, u := range us {
			names = append(names, u.Test)
		}
		return "[" + strings.Join(names, " ") + "]"
	}
	for _, c := range []struct {
		name               string
		m                  lang.Mutant
		killer             lang.UnitID
		skip               bool
		alone, rest, among string
	}{
		{"no unit ran the line", lang.Mutant{File: "calc.go", Line: 9}, lang.UnitID{}, true, "nil", "nil", "nil"},
		{"the units that ran it", lang.Mutant{File: "calc.go", Line: 4}, lang.UnitID{}, false, "nil", "[TestAdd TestSub]", "[TestAdd TestSub]"},
		{"its killer first", lang.Mutant{File: "calc.go", Line: 4}, lang.UnitID{"calc", "TestSub"}, false, "[TestSub]", "[TestAdd]", "[TestAdd]"},
		{"its killer first, the first that ran it", lang.Mutant{File: "calc.go", Line: 4}, lang.UnitID{"calc", "TestAdd"}, false, "[TestAdd]", "[TestSub]", "[TestSub]"},
		{"its killer alone ran it: no other to run after it (#637)", lang.Mutant{File: "calc.go", Line: 3}, lang.UnitID{"calc", "TestAdd"}, false, "nil", "[TestAdd]", "[TestAdd]"},
		{"killer did not run it", lang.Mutant{File: "calc.go", Line: 4}, lang.UnitID{"calc", "TestMul"}, false, "nil", "[TestAdd TestSub]", "[TestAdd TestSub]"},
		{"killer in another package", lang.Mutant{File: "calc.go", Line: 4}, lang.UnitID{"other", "TestSub"}, false, "nil", "[TestAdd TestSub]", "[TestAdd TestSub]"},
		{"unseen file: the units that ran its line", lang.Mutant{File: "./web/page.html", Line: 2}, lang.UnitID{}, false, "nil", "[TestPage]", "[TestPage]"},
		{"unseen file, no unit ran its line: skip, killer or not", lang.Mutant{File: "web/page.html", Line: 5}, lang.UnitID{"calc", "TestMul"}, true, "nil", "nil", "nil"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := covermap.PlanAgainst(covermap.Covering(cov.Units, c.m), c.killer)
			if got := [4]any{p.Skip, show(p.Alone), show(p.Rest), show(p.Among)}; got != [4]any{c.skip, c.alone, c.rest, c.among} {
				t.Errorf("got skip, alone, rest, among %v, want %v", got, [4]any{c.skip, c.alone, c.rest, c.among})
			}
		})
	}
}

// A mutant in a file a copy may run unseen, on a line no unit ran, is
// skipped, its killer too (Q105, #920): not all tests run for it.
func TestPlanForEmbeddedLoneKiller(t *testing.T) {
	killer := lang.Unit{Package: "calc", Test: "TestAdd"}

	p := covermap.PlanAgainst(covermap.Covering(lang.CoverageMap{Units: []lang.Unit{killer}, Unseen: []string{"page.html"}}.Units, lang.Mutant{File: "page.html", Line: 1}), lang.UnitID{"calc", "TestAdd"})

	if !p.Skip || p.Alone != nil || p.Rest != nil || p.Among != nil {
		t.Errorf("skip %v, alone %v, rest %v, among %v; want it skipped", p.Skip, p.Alone, p.Rest, p.Among)
	}
}

// The lines a package's tests ran, by file: its units whose top-level test
// is named, data sets included, or all its units (#180).
func TestRanBy(t *testing.T) {
	units := []lang.Unit{
		{Package: "calc", Test: "TestA", Ran: []lang.Block{{File: "mul.go", From: 1, To: 2}}},
		{Package: "e2e", Test: "TestA", Ran: []lang.Block{{File: "./calc.go", From: 3, To: 4}}},
		{Package: "e2e", Test: "TestA/row", Ran: []lang.Block{{File: "sub.go", From: 7, To: 7}}},
		{Package: "e2e", Test: "TestB", Ran: []lang.Block{{File: "calc.go", From: 9, To: 9}}},
	}
	for _, c := range []struct {
		name  string
		tests []string
		want  map[string]map[int]bool
	}{
		{"a test and its data sets", []string{"TestA"}, map[string]map[int]bool{"calc.go": {3: true, 4: true}, "sub.go": {7: true}}},
		{"all tests of the package", nil, map[string]map[int]bool{"calc.go": {3: true, 4: true, 9: true}, "sub.go": {7: true}}},
		{"no unit of that name", []string{"TestC"}, map[string]map[int]bool{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := covermap.RanBy(units, "e2e", c.tests)
			if !maps.EqualFunc(got, c.want, maps.Equal) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// Reaching are the top-level tests of a package whose units ran a block on
// the given lines of a file (#224, #298): the tests that reach a helper
// there, each once.
func TestReaching(t *testing.T) {
	units := []lang.Unit{
		{Package: "calc", Test: "TestA", Ran: []lang.Block{{File: "helpers_test.go", From: 6, To: 8}}},
		{Package: "calc", Test: "TestA/row", Ran: []lang.Block{{File: "helpers_test.go", From: 7, To: 7}}},
		{Package: "calc", Test: "TestB", Ran: []lang.Block{{File: "ops.go", From: 6, To: 6}}},
		{Package: "calc", Test: "TestC", Ran: []lang.Block{{File: "helpers_test.go", From: 12, To: 12}}},
		{Package: "other", Test: "TestD", Ran: []lang.Block{{File: "helpers_test.go", From: 6, To: 6}}},
		{Package: "calc", Test: "TestE", Ran: []lang.Block{{File: "./helpers_test.go", From: 7, To: 7}}},
	}

	got := covermap.Reaching(units, "calc", "helpers_test.go", map[int]bool{6: true, 7: true, 8: true})

	if want := []string{"TestA", "TestE"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A map is green once some unit ran and none failed (#193).
func TestGreen(t *testing.T) {
	passed := lang.Unit{Package: "calc", Test: "TestAdd"}
	failed := lang.Unit{Package: "calc", Test: "TestSub", Failed: true}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		want  bool
	}{
		{"no unit", nil, false},
		{"one passed", []lang.Unit{passed}, true},
		{"all passed", []lang.Unit{passed, passed}, true},
		{"one failed", []lang.Unit{passed, failed}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := covermap.Green(lang.CoverageMap{Units: c.units}); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestFirstFailed(t *testing.T) {
	units := []lang.Unit{{Package: "calc", Test: "TestA"}, {Package: "calc", Test: "TestB"}, {Package: "calc", Test: "TestC"}}
	for _, c := range []struct {
		name    string
		results map[lang.UnitID]bool
		want    lang.UnitID
	}{
		{"none ran", nil, lang.UnitID{}},
		{"all passed", map[lang.UnitID]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: true, {"calc", "TestC"}: true}, lang.UnitID{}},
		{"the first of two failed", map[lang.UnitID]bool{{"calc", "TestA"}: true, {"calc", "TestB"}: false, {"calc", "TestC"}: false}, lang.UnitID{"calc", "TestB"}},
		{"a failed unit not among units", map[lang.UnitID]bool{{"other", "TestA"}: false, {"calc", "TestC"}: false}, lang.UnitID{"calc", "TestC"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := covermap.FirstFailed(units, c.results); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
