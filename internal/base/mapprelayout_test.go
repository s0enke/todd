package base

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// laidOutMap is a map whose tree has calc.go with the functions funcs,
// tagged by test so two maps tell apart.
func laidOutMap(test string, funcs map[string]lang.Func) covermap.Taken {
	return covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.go": "h1"}, Shapes: map[string]lang.Shape{"calc.go": {Funcs: funcs}}},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: test}}},
	}
}

// A map from before Layout (a function with Layout "") is no map: its
// blocks may be off by a comment edit inside a function (#1648). This
// holds for the last green's map and for HEAD's.
func TestMapFromBeforeLayoutIsNone(t *testing.T) {
	old := map[string]lang.Func{"Add": {From: 3, To: 5}}
	laid := map[string]lang.Func{"Add": {From: 3, To: 5, Layout: "a1"}}
	partly := map[string]lang.Func{"Add": {From: 3, To: 5, Layout: "a1"}, "Sub": {From: 7, To: 9}}
	for name, tc := range map[string]struct {
		last, head *covermap.Taken
		want       *covermap.Taken
	}{
		"no map":                                     {},
		"the last green's, before Layout":            {last: ptr(laidOutMap("TestLast", old))},
		"the last green's, with Layout":              {last: ptr(laidOutMap("TestLast", laid)), want: ptr(laidOutMap("TestLast", laid))},
		"the last green's, one function without":     {last: ptr(laidOutMap("TestLast", partly))},
		"HEAD's, before Layout":                      {head: ptr(laidOutMap("TestHead", old))},
		"HEAD's, with Layout":                        {head: ptr(laidOutMap("TestHead", laid)), want: ptr(laidOutMap("TestHead", laid))},
		"the last green's before Layout, HEAD's not": {last: ptr(laidOutMap("TestLast", old)), head: ptr(laidOutMap("TestHead", laid)), want: ptr(laidOutMap("TestHead", laid))},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := t.TempDir()
			if tc.last != nil {
				if err := cachedir.Write(root, mapFile, *tc.last); err != nil {
					t.Fatal(err)
				}
			}
			if tc.head != nil {
				if err := cached.SaveHead(root, *tc.head); err != nil {
					t.Fatal(err)
				}
			}
			got, ok := Map(toy.Toy{}, runner.Config{}, root)
			if ok != (tc.want != nil) || ok && !reflect.DeepEqual(got, *tc.want) {
				t.Errorf("got %v (%v), want %v", got, ok, tc.want)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }
