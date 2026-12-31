package covcache

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A test that reruns in place of its data sets, for a new fixture each of
// them lists, is the only entry (#1528): a changed type names no data set of
// it beside it.
func TestStaleDataSetsTestAlone(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	typ := lang.Decl{Kind: "type", Source: "type T struct{ A int }", Type: "T", Lines: [2]int{11, 11}}
	grown := lang.Decl{Kind: "type", Source: "type T struct { B int }", Type: "T", Lines: [2]int{11, 11}}
	was, now := constTrees(
		map[string][]lang.Decl{"calc.go": {clause, typ}, "other.go": {clause}},
		map[string][]lang.Decl{"calc.go": {clause, grown}, "other.go": {clause}})
	was.Tree.Files["testdata/a"], now.Files["testdata/a"], now.Files["testdata/b"] = "h", "h", "h"
	pkg := was.Map.Units[0].Package
	was.Map.Units = []lang.Unit{{Package: pkg, Test: "TestCases/a", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}, Read: &lang.Reads{Dirs: []string{"testdata"}}}}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "calc.go", Line: 11}: {Lines: []lang.Line{{File: "calc.go", Line: 8}}}}, nil
	}
	conversions := func([]lang.Line) ([]lang.Line, error) { return nil, nil }

	stale, by, all := staleness.StaleWith(was, now, "", standing, conversions)

	var got []string
	for _, u := range stale {
		got = append(got, u.Test)
	}
	if all || !slices.Equal(got, []string{"TestCases"}) || !maps.Equal(by, map[string]int{"by_read": 1}) {
		t.Errorf("stale %v by %v (all: %v), want TestCases alone, by_read", got, by, all)
	}
}
