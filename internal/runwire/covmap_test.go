package runwire

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// The cached map stands while nothing it maps changed (#145): the one tool
// run is the package listing, which says that the tests link what they
// linked (#2229). A file no unit ran re-runs its package whole (Go's file in
// no package rebuilds the map, #192; toy's one package holds every file),
// and a run that fails is a problem, never a map.
func TestCoverageMapCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test,
	})
	l, c := toy.Toy{}, runner.LoadConfig()
	if _, _, problem := CoverageMap(git.Adapter{}, l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	for _, tc := range []struct {
		name    string
		files   map[string]string
		runs    bool // more than the one package listing
		problem bool
	}{
		{"nothing changed", nil, false, false},
		{"a file no unit ran", map[string]string{"notes/notes.txt": "x\n"}, true, false},
		{"a run that fails", map[string]string{"calc_test.toy": test + "test_broken() {\n"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := c
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			m, _, problem := CoverageMap(git.Adapter{}, l, c, root, tc.files)

			got := toytest.Records(t, c.Metrics)
			listed := len(got) > 0 && fmt.Sprintf("%q", got[0]["argv"]) == fmt.Sprintf("%q", l.DepsCommand())
			if !listed || len(got) > 1 != tc.runs {
				t.Errorf("log %v; want the package listing first, and more after it: %v", got, tc.runs)
			}
			if (problem != "") != tc.problem || !tc.problem && len(m.Units) == 0 {
				t.Errorf("map %v, problem %q; want a problem: %v", m.Units, problem, tc.problem)
			}
		})
	}
}
