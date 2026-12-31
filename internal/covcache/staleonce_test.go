package covcache

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// The stale list holds each unit one time, in its first place (#1964): a
// unit that covers several use lines of one changed type, and one that two
// causes name. The first cause counts it.
func TestStaleWithEachUnitOnce(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	typ := lang.Decl{Kind: "type", Source: "type T struct{ A int }", Type: "T", Lines: [2]int{11, 11}}
	grown := lang.Decl{Kind: "type", Source: "type T struct {\n\tA int\n\tB int\n}", Type: "T", Lines: [2]int{11, 14}}
	calc := func(n int) lang.Line { return lang.Line{File: "calc.go", Line: n} }
	at := func(n int) lang.Stand { return lang.Stand{Lines: []lang.Line{calc(n)}} }
	for _, c := range []struct {
		name     string
		testEdit bool // TestAdd changed too
		uses     map[lang.Line]lang.Stand
		converts []lang.Line
		want     []string
		by       map[string]int
	}{
		{"several use lines", false, map[lang.Line]lang.Stand{calc(11): at(8), calc(12): at(4), calc(13): at(9), calc(14): at(4)}, nil,
			[]string{"TestSub", "TestAdd"}, map[string]int{"by_decl": 2}},
		{"a use line and a conversion", false, map[lang.Line]lang.Stand{calc(12): at(8)}, []lang.Line{calc(8), calc(4)},
			[]string{"TestSub", "TestAdd"}, map[string]int{"by_decl": 1, "by_conv": 1}},
		{"a changed test that covers a use line", true, map[lang.Line]lang.Stand{calc(12): at(8), calc(13): at(4)}, nil,
			[]string{"TestAdd", "TestSub"}, map[string]int{"by_test": 1, "by_decl": 1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			was, now := constTrees(
				map[string][]lang.Decl{"calc.go": {clause, typ}, "other.go": {clause}},
				map[string][]lang.Decl{"calc.go": {clause, grown}, "other.go": {clause}})
			was.Map.Units[1].Ran = []lang.Block{{File: "calc.go", From: 8, To: 9}} // TestSub ran two lines
			if c.testEdit {
				now.Files["calc_test.go"] = "t2"
				now.Tests["calc_test.go"].Tests["TestAdd"] = "ta2"
			}
			standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { return c.uses, nil }
			conversions := func([]lang.Line) ([]lang.Line, error) { return c.converts, nil }

			stale, by, all := staleness.StaleWith(was, now, "", standing, conversions)

			var got []string
			for _, u := range stale {
				got = append(got, u.Test)
			}
			if all || !slices.Equal(got, c.want) || !maps.Equal(by, c.by) {
				t.Errorf("stale %v by %v (all: %v), want %v by %v", got, by, all, c.want, c.by)
			}
		})
	}
}
