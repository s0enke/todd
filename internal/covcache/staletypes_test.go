package covcache

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A changed type, a struct that gained a field, makes stale the tests that
// ran a line using it, through the standing answer (by_decl), and those
// that ran a line where a value of a type containing it becomes an
// interface, through the conversion answer (by_conv) (Q115, #1443). A
// conversion error, no conversion answer or a standing error keeps the
// package mark; a removed type makes nothing stale. The conversion answer
// is asked only when a type changed.
func TestStaleWithChangedType(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	add := lang.Decl{Kind: "func", Source: "func Add(a, b int) int { return a + b }", Func: "Add", Lines: [2]int{3, 5}}
	sub := lang.Decl{Kind: "func", Source: "func Sub(a, b int) int { return a - b }", Func: "Sub", Lines: [2]int{7, 9}}
	typ := lang.Decl{Kind: "type", Source: "type T struct{ A int }", Type: "T", Lines: [2]int{11, 11}}
	grown := lang.Decl{Kind: "type", Source: "type T struct {\n\tA int\n\tB int\n}", Type: "T", Lines: [2]int{11, 14}}
	limit := lang.Decl{Kind: "const", Source: "const limit = 1", Lines: [2]int{16, 16}}
	before := map[string][]lang.Decl{"calc.go": {clause, add, sub, typ, limit}, "other.go": {clause}}
	fieldAdded := map[string][]lang.Decl{"calc.go": {clause, add, sub, grown, limit}, "other.go": {clause}}
	typeLines := []lang.Line{{File: "calc.go", Line: 11}, {File: "calc.go", Line: 12}, {File: "calc.go", Line: 13}, {File: "calc.go", Line: 14}}
	usedBySub := map[lang.Line]lang.Stand{{File: "calc.go", Line: 12}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}
	inAdd := []lang.Line{{File: "calc.go", Line: 4}}
	whole := []string{"TestAdd", "TestSub"}
	byDir := map[string]int{"by_dir": 2}
	for _, c := range []struct {
		name       string
		is         map[string][]lang.Decl
		standing   map[lang.Line]lang.Stand
		serr       error
		conv       []lang.Line
		cerr       error
		none       bool // no conversion answer
		stale      []string
		by         map[string]int
		convAsked  []lang.Line
		standAsked []lang.Line
	}{
		{"a field added", fieldAdded, usedBySub, nil, inAdd, nil, false,
			[]string{"TestSub", "TestAdd"}, map[string]int{"by_decl": 1, "by_conv": 1}, typeLines, typeLines},
		{"a field added, converted nowhere", fieldAdded, usedBySub, nil, nil, nil, false,
			[]string{"TestSub"}, map[string]int{"by_decl": 1}, typeLines, typeLines},
		{"a conversion error", fieldAdded, usedBySub, nil, nil, errors.New("boom"), false,
			whole, byDir, typeLines, nil},
		{"no conversion answer", fieldAdded, usedBySub, nil, nil, nil, true,
			whole, byDir, nil, nil},
		{"a standing error", fieldAdded, nil, errors.New("boom"), inAdd, nil, false,
			whole, byDir, typeLines, typeLines},
		{"a removed type", map[string][]lang.Decl{"calc.go": {clause, add, sub, limit}, "other.go": {clause}}, usedBySub, nil, inAdd, nil, false,
			nil, map[string]int{}, nil, nil},
		{"a changed const alone", map[string][]lang.Decl{"calc.go": {clause, add, sub, typ, {Kind: "const", Source: "const limit = 2", Lines: [2]int{16, 16}}}, "other.go": {clause}},
			map[lang.Line]lang.Stand{{File: "calc.go", Line: 16}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil, inAdd, nil, false,
			[]string{"TestSub"}, map[string]int{"by_decl": 1}, nil, []lang.Line{{File: "calc.go", Line: 16}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, now := constTrees(before, c.is)
			var standAsked, convAsked []lang.Line
			standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
				standAsked = append(standAsked, lines...)
				return c.standing, c.serr
			}
			conversions := func(lines []lang.Line) ([]lang.Line, error) {
				if len(lines) == 0 {
					t.Error("asked conversions for no lines: a call runs the helper")
				}
				convAsked = append(convAsked, lines...)
				return c.conv, c.cerr
			}
			if c.none {
				conversions = nil
			}

			stale, by, all := staleness.StaleWith(was, now, "", standing, conversions)

			var tests []string
			for _, u := range stale {
				tests = append(tests, u.Test)
			}
			if all || !slices.Equal(tests, c.stale) || !maps.Equal(by, c.by) || !slices.Equal(convAsked, c.convAsked) || !slices.Equal(standAsked, c.standAsked) {
				t.Errorf("stale %v by %v (all: %v), asked conversions %v, standing %v; want %v by %v, %v, %v", tests, by, all, convAsked, standAsked, c.stale, c.by, c.convAsked, c.standAsked)
			}
		})
	}
}
