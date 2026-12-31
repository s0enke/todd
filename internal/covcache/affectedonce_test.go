package covcache

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// The affected list holds each unit one time (#1774): a unit that ran two
// use lines of a changed type, two conversion lines, two lines standing for
// an unseen file's lines, or the code of two dependent packages, and a
// failed one that is also stale. The counts by cause stay one for each unit.
func TestAffectedWithEachUnitOnce(t *testing.T) {
	clause := lang.Decl{Source: "package calc", Lines: [2]int{1, 1}}
	typ := lang.Decl{Kind: "type", Source: "type T struct{ A int }", Type: "T", Lines: [2]int{11, 11}}
	grown := lang.Decl{Kind: "type", Source: "type T struct {\n\tA int\n\tB int\n}", Type: "T", Lines: [2]int{11, 14}}
	before := map[string][]lang.Decl{"calc.go": {clause, typ}, "other.go": {clause}}
	fieldAdded := map[string][]lang.Decl{"calc.go": {clause, grown}, "other.go": {clause}}
	at := func(n int) lang.Stand { return lang.Stand{Lines: []lang.Line{{File: "calc.go", Line: n}}} }
	noDeps := func() (map[string][]string, map[string][]string) { return map[string][]string{}, map[string][]string{} }

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "helper.go"), []byte("x\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	type input struct {
		c           covermap.Cache
		now         covermap.Tree
		root        string
		standing    func([]lang.Line) (map[lang.Line]lang.Stand, error)
		conversions func([]lang.Line) ([]lang.Line, error)
		deps        func() (map[string][]string, map[string][]string)
	}
	typeChange := func(stands map[lang.Line]lang.Stand, conv []lang.Line) input {
		c, now := constTrees(before, fieldAdded)
		c.Map.Units[0].Ran = []lang.Block{{File: "calc.go", From: 4, To: 5}} // TestAdd ran lines 4 and 5
		return input{c, now, "",
			func([]lang.Line) (map[lang.Line]lang.Stand, error) { return stands, nil },
			func([]lang.Line) ([]lang.Line, error) { return conv, nil }, noDeps}
	}
	for _, c := range []struct {
		name string
		in   func() input
		want []string
		by   map[string]int
	}{
		{"two use lines of a changed type", func() input {
			return typeChange(map[lang.Line]lang.Stand{{File: "calc.go", Line: 12}: at(8), {File: "calc.go", Line: 13}: at(8)}, nil)
		}, []string{"calc:TestSub"}, map[string]int{"by_decl": 1}},
		{"two conversions", func() input {
			return typeChange(nil, []lang.Line{{File: "calc.go", Line: 4}, {File: "calc.go", Line: 5}})
		}, []string{"calc:TestAdd"}, map[string]int{"by_conv": 1}},
		{"a failed unit that is stale", func() input {
			in := typeChange(map[lang.Line]lang.Stand{{File: "calc.go", Line: 12}: at(8)}, nil)
			in.c.Map.Units[1].Failed = true
			return in
		}, []string{"calc:TestSub"}, map[string]int{"by_decl": 1}},
		{"two unseen lines", func() input {
			c := covermap.Cache{
				Tree: covermap.Tree{Files: map[string]string{"helper.go": "h1"}, Shapes: map[string]lang.Shape{}},
				Map: lang.CoverageMap{Unseen: []string{"helper.go"}, Packages: map[string]string{"calc": "."},
					Units: []lang.Unit{{Package: "calc", Test: "TestA", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}}},
			}
			now := covermap.Tree{Files: map[string]string{"helper.go": "h2"}, Shapes: map[string]lang.Shape{}}
			standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
				return map[lang.Line]lang.Stand{{File: "helper.go", Line: 1}: at(4), {File: "helper.go", Line: 2}: at(4)}, nil
			}
			return input{c, now, root, standing, nil, noDeps}
		}, []string{"calc:TestA"}, map[string]int{"by_unseen": 1}},
		{"two dependent packages", func() input {
			// calc/app and calc/web link calc, which the map cannot
			// answer for; TestRunsBoth ran the code of both.
			c := cached()
			c.Map.Packages["calc/app"] = "app"
			c.Map.Packages["calc/web"] = "web"
			c.Map.Units = append(c.Map.Units, lang.Unit{Package: "calc", Test: "TestRunsBoth",
				Ran: []lang.Block{{File: "app/main.go", From: 5, To: 5}, {File: "web/main.go", From: 5, To: 5}}})
			c.Deps = map[string][]string{"calc": nil, "calc/app": {"calc"}, "calc/web": {"calc"}}
			now := cached().Tree
			now.Files["calc.go"] = "h2"
			now.Shapes["calc.go"] = lang.Shape{Skeleton: "s2", Funcs: now.Shapes["calc.go"].Funcs}
			deps := func() (map[string][]string, map[string][]string) { return c.Deps, c.Deps }
			return input{c, now, "", nil, nil, deps}
		}, []string{"calc:TestAdd", "calc:TestSub", "calc/app:", "calc:TestRunsBoth", "calc/web:"}, map[string]int{"by_dir": 2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			in := c.in()

			got := []string{}
			for _, u := range staleness.AffectedWith(in.c, in.now, in.root, in.standing, in.conversions, in.deps) {
				got = append(got, u.Package+":"+u.Test)
			}
			_, by, _ := staleness.StaleWith(in.c, in.now, in.root, in.standing, in.conversions)

			if !slices.Equal(got, c.want) {
				t.Errorf("affected %v, want %v", got, c.want)
			}
			if !maps.Equal(by, c.by) {
				t.Errorf("by %v, want %v", by, c.by)
			}
		})
	}
}
