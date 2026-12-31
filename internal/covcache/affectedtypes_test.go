package covcache

import (
	"errors"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A check's affected tests follow the same rule for a changed type (Q95,
// Q115, #1443): its users' and converters' tests, not the tests of the
// packages that import its package; with a conversion error they are
// affected, and Fallback lists its package.
func TestAffectedWithChangedType(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	was := map[string][]lang.Decl{"calc.go": {clause, {Kind: "type", Source: "type T struct{ A int }", Type: "T", Lines: [2]int{11, 11}}}, "other.go": {clause}}
	is := map[string][]lang.Decl{"calc.go": {clause, {Kind: "type", Source: "type T struct{ A, B int }", Type: "T", Lines: [2]int{11, 11}}}, "other.go": {clause}}
	for _, c := range []struct {
		name string
		err  error
		want []lang.UnitID
	}{
		{"an answer", nil, []lang.UnitID{{"calc", "TestSub"}}},
		{"a conversion error", errors.New("boom"), []lang.UnitID{{"calc", "TestAdd"}, {"calc", "TestSub"}, {"calc/sub", ""}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			c0, now := constTrees(was, is)
			c0.Deps = map[string][]string{"calc": nil, "calc/sub": {"calc"}}
			deps := func() (map[string][]string, map[string][]string) { return c0.Deps, nil }
			standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, nil }
			conversions := func([]lang.Line) ([]lang.Line, error) {
				return []lang.Line{{File: "calc.go", Line: 8}}, c.err
			}

			var got []lang.UnitID
			for _, u := range staleness.AffectedWith(c0, now, "", standing, conversions, deps) {
				got = append(got, lang.UnitID{u.Package, u.Test})
			}

			if !slices.Equal(got, c.want) {
				t.Errorf("affected %v, want %v", got, c.want)
			}
		})
	}
	c0, now := constTrees(was, is)
	if got := staleness.Fallback(c0, now); !slices.Equal(got, []string{"calc"}) {
		t.Errorf("fallback %v, want calc", got)
	}
}
