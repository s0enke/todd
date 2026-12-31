package covcache

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// constTrees are a map whose calc.go and other.go declare was, by file,
// and the tree now with them declaring is: both files changed outside
// their functions.
func constTrees(was, is map[string][]lang.Decl) (covermap.Cache, covermap.Tree) {
	c := cached()
	c.Tree.Files["other.go"] = "o1"
	c.Tree.Shapes["other.go"] = lang.Shape{Skeleton: "o1"}
	c.Tree.Decls = was
	now := cached().Tree
	now.Files["calc.go"], now.Files["other.go"] = "h2", "o2"
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: now.Shapes["calc.go"].Funcs}
	now.Shapes["other.go"] = lang.Shape{Skeleton: "o2"}
	now.Decls = is
	return c, now
}

// A changed const makes stale only the tests that cover it (Q115, #1442):
// those that ran a line the standing answer gives for its lines, and the
// tests it names. Any other declaration that differs, a const of a map
// from before #1441 (no kind) or no standing answer keeps the package
// mark; a removed const or one moved to another file of its package makes
// nothing stale. Fallback, with no standing answer, still lists the package
// of a const it would have to ask about.
func TestStaleByChangedConst(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	add := lang.Decl{Kind: "func", Source: "func Add(a, b int) int { return a + b }", Func: "Add", Lines: [2]int{3, 5}}
	sub := lang.Decl{Kind: "func", Source: "func Sub(a, b int) int { return a - b }", Func: "Sub", Lines: [2]int{7, 9}}
	limit := lang.Decl{Kind: "const", Source: "const limit = 1", Lines: [2]int{11, 11}}
	changed := lang.Decl{Kind: "const", Source: "const limit = 2 +\n\t1", Lines: [2]int{11, 12}}
	usedBySub := map[lang.Line]lang.Stand{{File: "calc.go", Line: 11}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}
	asked := []lang.Line{{File: "calc.go", Line: 11}, {File: "calc.go", Line: 12}}
	whole := []string{"TestAdd", "TestSub"}
	byDir := map[string]int{"by_dir": 2}
	for _, c := range []struct {
		name     string
		was, is  map[string][]lang.Decl
		answer   map[lang.Line]lang.Stand
		err      error
		none     bool // no standing answer
		stale    []string
		by       map[string]int
		fallback []string
		asked    []lang.Line
	}{
		{"a changed const", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, changed}, "other.go": {clause}},
			usedBySub, nil, false, []string{"TestSub"}, map[string]int{"by_decl": 1}, []string{"calc"}, asked},
		{"a changed one-line const a test names", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, {Kind: "const", Source: "const limit = 3", Lines: [2]int{11, 11}}}, "other.go": {clause}},
			map[lang.Line]lang.Stand{{File: "calc.go", Line: 11}: {Tests: []lang.Unit{{Package: "calc", Test: "TestAdd"}}}}, nil, false, []string{"TestAdd"}, map[string]int{"by_decl": 1}, []string{"calc"}, []lang.Line{{File: "calc.go", Line: 11}}},
		{"a changed const and a function's body", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, {Kind: "func", Source: "func Add(a, b int) int { return b + a }", Func: "Add", Lines: [2]int{3, 5}}, sub, changed}, "other.go": {clause}},
			usedBySub, nil, false, whole, map[string]int{"by_func": 1, "by_decl": 1}, []string{"calc"}, asked},
		{"a var added beside a changed const", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, changed, {Kind: "var", Source: "var x = 1", Lines: [2]int{13, 13}}}, "other.go": {clause}},
			usedBySub, nil, false, whole, byDir, []string{"calc"}, nil},
		{"a removed const", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub}, "other.go": {clause}},
			usedBySub, nil, false, nil, map[string]int{}, nil, nil},
		{"a const moved to another file", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub}, "other.go": {clause, {Kind: "const", Source: "const limit = 1", Lines: [2]int{3, 3}}}},
			usedBySub, nil, false, nil, map[string]int{}, nil, nil},
		{"a changed var initializer", map[string][]lang.Decl{"calc.go": {clause, add, sub, {Kind: "var", Source: "var limit = 1", Lines: [2]int{11, 11}}}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, {Kind: "var", Source: "var limit = 2", Lines: [2]int{11, 11}}}, "other.go": {clause}},
			usedBySub, nil, false, whole, byDir, []string{"calc"}, nil},
		{"a const of a map from before #1441", map[string][]lang.Decl{"calc.go": {clause, add, sub, {Source: "const limit = 1"}}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, changed}, "other.go": {clause}},
			usedBySub, nil, false, whole, byDir, []string{"calc"}, nil},
		{"a standing error", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, changed}, "other.go": {clause}},
			nil, errors.New("boom"), false, whole, byDir, []string{"calc"}, asked},
		{"no standing answer", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, map[string][]lang.Decl{"calc.go": {clause, add, sub, changed}, "other.go": {clause}},
			nil, nil, true, whole, byDir, []string{"calc"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, now := constTrees(c.was, c.is)
			if c.is["calc.go"][1].Source != add.Source { // Add's body changed too
				now.Shapes["calc.go"].Funcs["Add"] = lang.Func{Body: "add2", From: 3, To: 5}
			}
			var got []lang.Line
			standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
				if len(lines) == 0 {
					t.Error("asked standing for no lines: a call runs the adapter")
				}
				got = append(got, lines...)
				return c.answer, c.err
			}
			if c.none {
				standing = nil
			}

			stale, by, all := staleness.StaleWith(was, now, "", standing, nil)
			fallback := staleness.Fallback(was, now)

			var tests []string
			for _, u := range stale {
				tests = append(tests, u.Test)
			}
			if all || !slices.Equal(tests, c.stale) || !maps.Equal(by, c.by) || !slices.Equal(fallback, c.fallback) || !slices.Equal(got, c.asked) {
				t.Errorf("stale %v by %v (all: %v), fallback %v, asked %v; want %v by %v, %v, %v", tests, by, all, fallback, got, c.stale, c.by, c.fallback, c.asked)
			}
		})
	}
}

// The standing answer gives lines of the tree now, and the map holds the
// lines its tests ran in the tree it was built from: a changed const that
// grew pushes the function using it down, and the test that ran that
// function is stale at its line now (#1442).
func TestStaleByChangedConstMovedUse(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	was, now := constTrees(
		map[string][]lang.Decl{"calc.go": {clause, {Kind: "const", Source: "const limit = 1", Lines: [2]int{2, 2}}}, "other.go": {clause}},
		map[string][]lang.Decl{"calc.go": {clause, {Kind: "const", Source: "const limit = 2 +\n\t1 +\n\t1", Lines: [2]int{2, 4}}}, "other.go": {clause}},
	)
	now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: map[string]lang.Func{
		"Add": {Body: "add1", From: 5, To: 7},
		"Sub": {Body: "sub1", From: 9, To: 11},
	}}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "calc.go", Line: 4}: {Lines: []lang.Line{{File: "calc.go", Line: 10}}}}, nil
	}

	stale, _, all := staleness.StaleWith(was, now, "", standing, nil)

	if all || len(stale) != 1 || stale[0].Test != "TestSub" {
		t.Errorf("stale %v (all: %v), want TestSub", stale, all)
	}
}

// A check's affected tests follow the same rule (Q95, Q115): a changed
// const affects its covering tests and not the tests of the packages that
// import its package; with no standing answer they are affected, as the
// package's change is one the map cannot answer.
func TestAffectedWithChangedConst(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	was := map[string][]lang.Decl{"calc.go": {clause, {Kind: "const", Source: "const limit = 1", Lines: [2]int{11, 11}}}, "other.go": {clause}}
	is := map[string][]lang.Decl{"calc.go": {clause, {Kind: "const", Source: "const limit = 2", Lines: [2]int{11, 11}}}, "other.go": {clause}}
	usedBySub := map[lang.Line]lang.Stand{{File: "calc.go", Line: 11}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}
	for _, c := range []struct {
		name string
		err  error
		want []lang.UnitID
	}{
		{"an answer", nil, []lang.UnitID{{"calc", "TestSub"}}},
		{"a standing error", errors.New("boom"), []lang.UnitID{{"calc", "TestAdd"}, {"calc", "TestSub"}, {"calc/sub", ""}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			c0, now := constTrees(was, is)
			c0.Deps = map[string][]string{"calc": nil, "calc/sub": {"calc"}}
			deps := func() (map[string][]string, map[string][]string) { return c0.Deps, nil }
			standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { return usedBySub, c.err }

			var got []lang.UnitID
			for _, u := range staleness.AffectedWith(c0, now, "", standing, nil, deps) {
				got = append(got, lang.UnitID{u.Package, u.Test})
			}

			if !slices.Equal(got, c.want) {
				t.Errorf("affected %v, want %v", got, c.want)
			}
		})
	}
}
