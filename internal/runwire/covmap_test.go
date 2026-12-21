package runwire

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runner/runtest"
)

// The cached map stands while nothing it maps changed (#145): no tool runs.
// A file no unit ran re-runs its package whole (Go's file in no package
// rebuilds the map, #192; toy's one package holds every file), and a run
// that fails is a problem, never a map.
func TestCoverageMapCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": test,
	})
	l, c := toy.Toy{}, runner.LoadConfig()
	if _, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	for _, tc := range []struct {
		name    string
		files   map[string]string
		runs    bool
		problem bool
	}{
		{"nothing changed", nil, false, false},
		{"a file no unit ran", map[string]string{"notes/notes.txt": "x\n"}, true, false},
		{"a run that fails", map[string]string{"calc_test.toy": test + "test_broken() {\n"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := c
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			m, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, tc.files)

			if ran := len(runtest.Records(t, c.Metrics)) > 0; ran != tc.runs {
				t.Errorf("tool runs: %v, want %v", ran, tc.runs)
			}
			if (problem != "") != tc.problem || !tc.problem && len(m.Units) == 0 {
				t.Errorf("map %v, problem %q; want a problem: %v", m.Units, problem, tc.problem)
			}
		})
	}
}
