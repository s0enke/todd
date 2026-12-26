package base

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// With no map of the last green, the last green is mapped first (#1868). The
// metrics line then names no file.
func TestMapInStepMapsALastGreenWithNoMap(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	r, _ := Load(root)
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

	m, problem := MapInStep(repo, toy.Toy{}, c, root, r)

	if problem != "" || !m.Held() || len(m.Map.Units) != 1 {
		t.Errorf("problem %q, held %v, units %v; want none, held, test_add's", problem, m.Held(), m.Map.Units)
	}
	if got := inStepLines(c); len(got) != 1 || !strings.Contains(got[0], `"file":""`) {
		t.Errorf("metrics lines %q, want one with no file", got)
	}
}

// The problem of that run is given, and there is still no map (#1868).
func TestMapInStepGivesTheRunsProblemWithNoMap(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	r, _ := Load(root)

	if m, problem := MapInStep(repo, unitsFail{}, runner.LoadConfig(), root, r); problem == "" || m.Held() {
		t.Errorf("problem %q, held %v; want the run's, not held", problem, m.Held())
	}
}

// Before the first last green nothing is mapped first (#1868): a run would
// give unitsFail's problem.
func TestMapInStepRunsNothingBeforeTheFirstLastGreen(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	if err := covcache.Write(root, recordFile, "lost"); err != nil { // no record parses from it
		t.Fatal(err)
	}

	if m, problem := MapInStep(repo, unitsFail{}, runner.LoadConfig(), root, cycle.Rev("HEAD")); problem != "" || m.Held() {
		t.Errorf("problem %q, held %v; want none, not held", problem, m.Held())
	}
}
