package mutation

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// storedLimit is toy with a fingerprint, so the outcome store keeps its
// unit results (Q88).
type storedLimit struct{ fingerprinted }

// A caught set whose units are all stored gets a limit no shorter than with
// none stored (#1547): a stored result has no duration, so the timing run
// takes none and runs. The runs after it still take the store. The unit
// sleeps 0.4 s, so a timed run's limit rounds to 11 s, a run of nothing to
// 10 s.
func TestConfirmLimitStoredUnits(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_slow() {\n\tsleep 0.4\n}\n",
	})
	l, c := storedLimit{}, runner.LoadConfig()
	c.Cache, c.Metrics = t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	units := []lang.Unit{{Package: ".", Test: "test_slow"}}
	if r, _, problem := runner.UnitsResult(l, c, root, nil, units); r != lang.Green || problem != "" {
		t.Fatalf("storing run: %v, problem %q; want green", r, problem)
	}
	none, _ := confirmLimit(l, runner.LoadConfig(), root, nil, units, nil, nil) // no store

	all, green := confirmLimit(l, c, root, nil, units, nil, nil) // every unit stored

	if all < none || !green {
		t.Errorf("limit with every unit stored %v, green %v; want green, no shorter than %v, the limit with none stored", all, green, none)
	}
	if hits := metricsNamed(t, c.Metrics, "store hit"); len(hits) != 0 {
		t.Errorf("timing run: store hits %v; want none", hits)
	}
	_, _, _ = runner.UnitsResult(l, c, root, nil, units)
	if hits := metricsNamed(t, c.Metrics, "store hit"); len(hits) != 1 {
		t.Errorf("run after the timing run: store hits %v; want one", hits)
	}
}
