package covcache

import (
	"maps"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// linkedMap is a kept map of three packages: app links core, and a test of
// cli ran app's code as a child (#194).
func linkedMap() covermap.Cache {
	return covermap.Cache{
		Tree: covermap.Tree{
			Files: map[string]string{"app/a.go": "1", "app/a_test.go": "1", "core/c.go": "1", "cli/m.go": "1"},
			Tests: map[string]covermap.TestFile{"app/a_test.go": {NonTests: "n", Tests: map[string]string{"TestA": "a"}}},
		},
		Map: lang.CoverageMap{
			Packages: map[string]string{"m/app": "app", "m/core": "core", "m/cli": "cli"},
			Units: []lang.Unit{
				{Package: "m/app", Test: "TestA", Ran: []lang.Block{{File: "app/a.go", From: 3, To: 4}}},
				{Package: "m/core", Test: "TestF", Ran: []lang.Block{{File: "core/c.go", From: 3, To: 4}}},
				{Package: "m/cli", Test: "TestRunsApp", Ran: []lang.Block{{File: "app/a.go", From: 3, To: 4}}},
			},
		},
		Deps: map[string][]string{"m/app": {"m/app", "m/core"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}},
	}
}

func unitNames(units []lang.Unit) []string {
	names := []string{}
	for _, u := range units {
		names = append(names, u.Package+":"+u.Test)
	}
	return names
}

// A package that links another set of packages than the map knows runs its
// tests whole, and the units that ran its code run too (Q66, #2229).
func TestRelinked(t *testing.T) {
	for _, c := range []struct {
		name   string
		known  func(*covermap.Cache)
		listed map[string][]string
		want   []string
	}{
		{"the same set, in another order and with a repeat", func(*covermap.Cache) {},
			map[string][]string{"m/app": {"m/core", "m/app", "m/core"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}}, []string{}},
		{"one more package", func(*covermap.Cache) {},
			map[string][]string{"m/app": {"m/app", "m/core", "m/side"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}}, []string{"m/app:", "m/cli:TestRunsApp"}},
		{"one package less", func(*covermap.Cache) {},
			map[string][]string{"m/app": {"m/app"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}}, []string{"m/app:", "m/cli:TestRunsApp"}},
		{"a package that the map does not know, without links", func(c *covermap.Cache) { delete(c.Deps, "m/core") },
			map[string][]string{"m/app": {"m/app", "m/core"}, "m/core": nil, "m/cli": {"m/cli"}}, []string{"m/core:"}},
		{"a map that does not know its links", func(c *covermap.Cache) { c.Deps = nil },
			linkedMap().Deps, []string{"m/app:", "m/cli:", "m/core:"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			kept := linkedMap()
			c.known(&kept)

			if got := unitNames(staleness.Relinked(kept, c.listed)); !slices.Equal(got, c.want) {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// A reordered package runs whole (#2233), and so none of its units runs
// beside it: the test of m/cli runs the code of m/app, which links others.
func TestStaleLinkedOfAReorderedPackage(t *testing.T) {
	more := map[string][]string{"m/app": {"m/app", "m/core", "m/side"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}}

	stale, by, all := staleness.StaleLinked(linkedMap(), linkedMap().Tree, "", nil, nil, more, lang.Unit{Package: "m/cli"})

	if got := unitNames(stale); !slices.Equal(got, []string{"m/app:", "m/cli:"}) || !maps.Equal(by, map[string]int{"whole_pkgs": 2}) || all {
		t.Errorf("got %v by %v (all: %v), want m/app and m/cli whole", got, by, all)
	}
}

// The stale units of a kept map with the links of the tree: a relinked
// package runs whole and none of its units runs beside it (#473, #2229).
func TestStaleLinked(t *testing.T) {
	more := map[string][]string{"m/app": {"m/app", "m/core", "m/side"}, "m/core": {"m/core"}, "m/cli": {"m/cli"}}
	for _, c := range []struct {
		name   string
		change func(*covermap.Tree)
		listed map[string][]string
		want   []string
		by     map[string]int
		all    bool
	}{
		{"the same links", func(*covermap.Tree) {}, linkedMap().Deps, []string{}, map[string]int{}, false},
		{"other links", func(*covermap.Tree) {}, more, []string{"m/cli:TestRunsApp", "m/app:"}, map[string]int{"by_link": 1, "whole_pkgs": 1}, false},
		{"other links and a new test in the relinked package", func(n *covermap.Tree) {
			n.Files["app/a_test.go"] = "2"
			n.Tests["app/a_test.go"] = covermap.TestFile{NonTests: "n", Tests: map[string]string{"TestA": "a", "TestNew": "new"}}
		}, more, []string{"m/cli:TestRunsApp", "m/app:"}, map[string]int{"by_link": 1, "whole_pkgs": 1}, false},
		{"other links, and the package of the program's test runs whole", func(n *covermap.Tree) {
			n.Files["cli/data.txt"] = "new"
		}, more, []string{"m/app:", "m/cli:"}, map[string]int{"whole_pkgs": 2}, false},
		{"no package graph", func(*covermap.Tree) {}, nil, []string{}, map[string]int{}, false},
		{"another environment", func(n *covermap.Tree) { n.Environment = "go2" }, more, []string{}, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := linkedMap().Tree
			c.change(&now)

			stale, by, all := staleness.StaleLinked(linkedMap(), now, "", nil, nil, c.listed)

			if got := unitNames(stale); !slices.Equal(got, c.want) || !maps.Equal(by, c.by) || all != c.all {
				t.Errorf("got %v by %v (all: %v), want %v by %v (all: %v)", got, by, all, c.want, c.by, c.all)
			}
		})
	}
}
