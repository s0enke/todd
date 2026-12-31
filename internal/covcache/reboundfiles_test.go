package covcache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A const that moved to a new file, with another binding, makes stale the
// tests that cover it, as in a file that both trees have (#2231). The new
// file's package clause makes stale the tests that ran code of the dir (Q115),
// here TestF; the package does not run whole.
func TestStaleReboundConstInANewFile(t *testing.T) {
	clause := lang.Decl{Source: "package a", Removable: true, Addable: true}
	k := lang.Decl{Kind: "const", Source: "const K = x.K", Removable: true, Addable: true, Names: "K", Lines: [2]int{5, 5}}
	kept := covermap.Cache{
		Tree: covermap.Tree{
			Files:    map[string]string{"a/one.go": "1"},
			Shapes:   map[string]lang.Shape{"a/one.go": {Skeleton: "one", Funcs: map[string]lang.Func{"F": {Body: "f", From: 7, To: 9}}}},
			Decls:    map[string][]lang.Decl{"a/one.go": {clause, k}},
			Bindings: lang.Bindings{"a/one.go": {"K": {{Name: "x.K", Path: "m/good"}}}},
		},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/a": "a", "m/b": "b"},
			Units: []lang.Unit{
				{Package: "m/a", Test: "TestF", Ran: []lang.Block{{File: "a/one.go", From: 7, To: 9}}},
				{Package: "m/b", Test: "TestK", Ran: []lang.Block{{File: "b/b.go", From: 5, To: 7}}},
			},
		},
	}
	now := covermap.Tree{
		Files:    map[string]string{"a/one.go": "2", "a/new.go": "1"},
		Shapes:   map[string]lang.Shape{"a/one.go": {Skeleton: "one2", Funcs: map[string]lang.Func{"F": {Body: "f", From: 7, To: 9}}}, "a/new.go": {Skeleton: "new", Imports: "x"}},
		Decls:    map[string][]lang.Decl{"a/one.go": {clause}, "a/new.go": {clause, k}},
		Bindings: lang.Bindings{"a/one.go": {}, "a/new.go": {"K": {{Name: "x.K", Path: "m/bad"}}}},
	}
	standing := func(lines []lang.Line) (map[lang.Line]lang.Stand, error) {
		at := map[lang.Line]lang.Stand{}
		for _, l := range lines {
			at[l] = lang.Stand{Lines: []lang.Line{{File: "b/b.go", Line: 6}}}
		}
		return at, nil
	}

	stale, _, all := staleness.StaleWith(kept, now, "", standing, nil)

	if len(stale) != 2 || stale[0].Test != "TestF" || stale[1].Test != "TestK" || all {
		t.Errorf("got %v (all: %v), want TestF and TestK", stale, all)
	}
}

// An unseen file with the same content and another binding re-runs the units
// that cover its lines (#2231): a name of a dot import can come from another
// package now.
func TestStaleReboundUnseenFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "helper.go"), []byte("a\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tree := func(from string) covermap.Tree {
		return covermap.Tree{
			Files:    map[string]string{"helper.go": "1"},
			Shapes:   map[string]lang.Shape{"helper.go": {Funcs: map[string]lang.Func{"A": {Body: "a", From: 1, To: 1}}}},
			Bindings: lang.Bindings{"helper.go": {"A": {{Name: "F", Path: from}}}},
		}
	}
	kept := covermap.Cache{Tree: tree("m/good"), Map: lang.CoverageMap{
		Unseen:   []string{"helper.go"},
		Packages: map[string]string{"m/calc": "calc"},
		Units:    []lang.Unit{{Package: "m/calc", Test: "TestA", Ran: []lang.Block{{File: "calc/calc.go", From: 3, To: 5}}}},
	}}
	standing := func([]lang.Line) (map[lang.Line]lang.Stand, error) {
		return map[lang.Line]lang.Stand{{File: "helper.go", Line: 1}: {Lines: []lang.Line{{File: "calc/calc.go", Line: 4}}}}, nil
	}

	for from, want := range map[string]int{"m/bad": 1, "m/good": 0} {
		stale, _, all := staleness.StaleWith(kept, tree(from), root, standing, nil)

		if len(stale) != want || all {
			t.Errorf("F from %s: got %v (all: %v), want %d stale", from, stale, all, want)
		}
	}
}
