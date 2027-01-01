package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// linkStore holds one kept map and notes the maps saved.
type linkStore struct {
	kept  covermap.Taken
	saved []covermap.Taken
}

func (s *linkStore) Nearest(string, covermap.Tree) (covermap.Taken, bool) { return s.kept, true }
func (s *linkStore) NearestProven(string, covermap.Tree) []covermap.Taken { return nil }
func (s *linkStore) Save(_ string, c covermap.Taken) error {
	s.saved = append(s.saved, c)
	return nil
}

// linkRun notes the units of each run, "every" for all, and answers with
// TestA and TestF.
type linkRun struct{ asked []string }

func (r *linkRun) Units(_ string, _ map[string]string, only []lang.Unit) testrun.MapA {
	if only == nil {
		r.asked = append(r.asked, "every")
	}
	for _, u := range only {
		r.asked = append(r.asked, u.Package+":"+u.Test)
	}
	return testrun.MapA{Map: linkMap()}
}

func linkMap() lang.CoverageMap {
	return lang.CoverageMap{
		Packages: map[string]string{"m/app": "app", "m/core": "core"},
		Units: []lang.Unit{
			{Package: "m/app", Test: "TestA", Ran: []lang.Block{{File: "app/a.go", From: 3, To: 4}}},
			{Package: "m/core", Test: "TestF", Ran: []lang.Block{{File: "core/c.go", From: 3, To: 4}}},
		},
	}
}

// The refresh runs each package whole that links another set of packages
// than the kept map knows, and keeps the new map with the links of its tree
// (Q66, #2229). A tree that cannot be listed runs every unit.
func TestMapsRunsARelinkedPackageWhole(t *testing.T) {
	tree := covermap.Tree{Files: map[string]string{"app/a.go": "1", "core/c.go": "1"}}
	same := map[string][]string{"m/app": {"m/app", "m/core"}, "m/core": {"m/core"}}
	more := map[string][]string{"m/app": {"m/app", "m/core", "m/side"}, "m/core": {"m/core"}}
	for _, c := range []struct {
		name   string
		known  map[string][]string // of the kept map
		listed map[string][]string
		ok     bool
		asked  []string
	}{
		{"the same links", same, same, true, nil},
		{"other links", same, more, true, []string{"m/app:"}},
		{"a kept map without its links", nil, same, true, []string{"m/app:", "m/core:"}},
		{"no package graph", nil, nil, true, nil},
		{"a tree that cannot be listed", same, nil, false, []string{"every"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			store := &linkStore{kept: covermap.Taken{Tree: tree, Map: linkMap(), Deps: c.known}}
			run := &linkRun{}
			lists := 0
			m := Maps{
				Inner: run,
				Kept:  store,
				Scan: func(testrun.MapQ) (Scanned, string) {
					return Scanned{Now: tree, Deps: func() (map[string][]string, bool) {
						lists++
						if len(run.asked) > 0 {
							t.Error("listed the tree after a run, want before it")
						}
						return c.listed, c.ok
					}}, ""
				},
				Log: func(string, ...any) {},
			}

			a := m.Map(testrun.MapQ{Root: "/root"})

			if a.Problem != "" || !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %v (problem %q), want %v", run.asked, a.Problem, c.asked)
			}
			if lists != 1 {
				t.Errorf("listed the tree %d times, want once", lists)
			}
			if len(store.saved) != 1 || !reflect.DeepEqual(store.saved[0].Deps, c.listed) {
				t.Errorf("saved %+v, want one map with the links %v", store.saved, c.listed)
			}
		})
	}
}

// The coverage map line says how many units ran because they ran the code
// of a relinked package (#1015, #2229).
func TestMapsLogsTheUnitsOfARelinkedPackage(t *testing.T) {
	tree := covermap.Tree{Files: map[string]string{"app/a.go": "1", "core/c.go": "1"}}
	kept := linkMap()
	kept.Units[1].Ran = kept.Units[0].Ran // TestF runs app as a child
	var line []any
	m := Maps{
		Inner: &linkRun{},
		Kept:  &linkStore{kept: covermap.Taken{Tree: tree, Map: kept, Deps: map[string][]string{"m/app": nil, "m/core": nil}}},
		Scan: func(testrun.MapQ) (Scanned, string) {
			return Scanned{Now: tree, Deps: func() (map[string][]string, bool) {
				return map[string][]string{"m/app": {"m/side"}, "m/core": nil}, true
			}}, ""
		},
		Log: func(msg string, args ...any) {
			if msg == "coverage map" {
				line = args
			}
		},
	}
	m.Events = lined(m.Log)

	m.Map(testrun.MapQ{Root: "/root"})

	for _, cause := range []string{"by_link", "whole_pkgs"} {
		if i := slices.Index(line, any(cause)); i < 0 || line[i+1] != 1 {
			t.Errorf("logged %v, want %s 1", line, cause)
		}
	}
}
