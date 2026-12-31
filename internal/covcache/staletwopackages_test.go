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

// A missing answer marks only the packages it is missing for (#1491):
// limits changed a const and model a type, each used by its TestUser and
// not by its TestOther. With no conversion answer model re-runs whole and
// limits keeps its const's users; with no standing answer for the const it
// is the other way round.
func TestStaleWithMarksOnlyTheUnansweredPackage(t *testing.T) {
	tree := func(h, constant, typ string) covermap.Tree {
		return covermap.Tree{
			Files:  map[string]string{"limits/l.go": h, "model/m.go": h},
			Shapes: map[string]lang.Shape{"limits/l.go": {Skeleton: h}, "model/m.go": {Skeleton: h}},
			Decls: map[string][]lang.Decl{
				"limits/l.go": {{Kind: "const", Source: constant, Lines: [2]int{3, 3}}},
				"model/m.go":  {{Kind: "type", Source: typ, Type: "T", Lines: [2]int{3, 3}}},
			},
		}
	}
	ran := func(file string, line int) []lang.Block { return []lang.Block{{File: file, From: line, To: line}} }
	was := covermap.Cache{
		Tree: tree("h1", "const limit = 1", "type T struct{ A int }"),
		Map: lang.CoverageMap{Units: []lang.Unit{
			{Package: "limits", Test: "TestUser", Ran: ran("limits/l.go", 6)},
			{Package: "limits", Test: "TestOther", Ran: ran("limits/l.go", 9)},
			{Package: "model", Test: "TestUser", Ran: ran("model/m.go", 6)},
			{Package: "model", Test: "TestOther", Ran: ran("model/m.go", 9)},
		}, Packages: map[string]string{"limits": "limits", "model": "model"}},
	}
	now := tree("h2", "const limit = 2", "type T struct{ A, B int }")
	convertedNowhere := func([]lang.Line) ([]lang.Line, error) { return nil, nil }
	for _, c := range []struct {
		name        string
		unanswered  string // the file whose lines standing fails for
		conversions func([]lang.Line) ([]lang.Line, error)
		want        []lang.UnitID
	}{
		{"no conversion answer", "", nil,
			[]lang.UnitID{{"model", "TestUser"}, {"model", "TestOther"}, {"limits", "TestUser"}}},
		{"no standing answer for the const", "limits/l.go", convertedNowhere,
			[]lang.UnitID{{"limits", "TestUser"}, {"limits", "TestOther"}, {"model", "TestUser"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
				stands := map[lang.Line]lang.Stand{}
				for _, l := range lines {
					if l.File == c.unanswered {
						return nil, errors.New("boom")
					}
					stands[l] = lang.Stand{Lines: []lang.Line{{File: l.File, Line: 6}}}
				}
				return stands, nil
			}

			stale, by, all := staleness.StaleWith(was, now, "", standing, c.conversions)

			var got []lang.UnitID
			for _, u := range stale {
				got = append(got, lang.UnitID{u.Package, u.Test})
			}
			if want := map[string]int{"by_dir": 2, "by_decl": 1}; all || !slices.Equal(got, c.want) || !maps.Equal(by, want) {
				t.Errorf("stale %v by %v (all: %v), want %v by %v", got, by, all, c.want, want)
			}
		})
	}
}
