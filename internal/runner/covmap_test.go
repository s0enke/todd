package runner

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/golang"
)

// The cached map stands while nothing it maps changed (#145): no tool runs.
// A change no package holds rebuilds it (#192), and a run that fails is a
// problem, never a map.
func TestCoverageMapCache(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	test := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go": test,
	})
	l, c := golang.Go{}, LoadConfig()
	if _, _, problem := CoverageMap(l, c, root, nil); problem != "" {
		t.Fatal(problem)
	}
	for _, tc := range []struct {
		name    string
		files   map[string]string
		runs    bool
		problem bool
	}{
		{"nothing changed", nil, false, false},
		{"a file in no package", map[string]string{"notes.txt": "x\n"}, true, false},
		{"a run that fails", map[string]string{"calc/calc_test.go": test + "\nfunc broken(\n"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := c
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			m, _, problem := CoverageMap(l, c, root, tc.files)

			if ran := len(records(t, c.Metrics)) > 0; ran != tc.runs {
				t.Errorf("tool runs: %v, want %v", ran, tc.runs)
			}
			if (problem != "") != tc.problem || !tc.problem && len(m.Units) == 0 {
				t.Errorf("map %v, problem %q; want a problem: %v", m.Units, problem, tc.problem)
			}
		})
	}
}
