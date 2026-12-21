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

// Each coverage map run logs one "coverage map" line (#532): the call's
// time, whether it built the map in full or only its stale units, how many
// units ran and how many the map holds; a run that fails says why. A call
// that runs nothing logs none.
func TestCoverageMapLogsItsRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	addTest := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": addTest,
		"zero.toy":      "zero() {\n\techo 0\n}\n",
		"zero_test.toy": ". ./zero.toy\ntest_zero() {\n\t[ \"$(zero)\" = 0 ]\n}\n",
	})
	l, c := toy.Toy{}, runner.LoadConfig()
	for _, step := range []struct {
		name         string
		files        map[string]string
		lines        int
		cached       string
		units, total float64
		failed       bool
	}{
		{"first call", nil, 1, "full", 2, 2, false},
		{"nothing changed", nil, 0, "", 0, 0, false},
		{"a body changed", map[string]string{"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n"}, 1, "stale", 1, 2, false},
		{"a run that fails", map[string]string{"calc_test.toy": addTest + "test_broken() {\n"}, 1, "stale", 0, 0, true},
	} {
		c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

		_, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, step.files)

		var lines []map[string]any
		for _, r := range runtest.Records(t, c.Metrics) {
			if r["msg"] == "coverage map" {
				lines = append(lines, r)
			}
		}
		if len(lines) != step.lines || (problem != "") != step.failed {
			t.Errorf("%s: %d coverage map lines, problem %q; want %d, a problem: %v", step.name, len(lines), problem, step.lines, step.failed)
			continue
		}
		if step.lines == 0 {
			continue
		}
		r := lines[0]
		if _, ok := r["ms"].(float64); !ok || r["cached"] != step.cached || r["units"] != step.units || r["total"] != step.total || r["timed_out"] != false || (r["problem"] != nil) != step.failed {
			t.Errorf("%s: line %v; want cached %q, units %v, total %v, timed_out false, a problem: %v", step.name, r, step.cached, step.units, step.total, step.failed)
		}
	}
}
