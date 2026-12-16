package mutation

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestSetPassOneKeyIsTheMutatorsArgv through SetBy (#1362): the helper's
// store key is the run's own mutation argv (#1102), so a plain run and a
// run of the tests the selection chooses share no stored report. The
// plain run stores first; the choosing run misses it and runs its own
// helper with the choice.
func TestSetByPassOneKeyIsTheRunsArgv(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e plain\\n' > report"}}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

	if _, problem := SetBy(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem) // the plain run stores "e plain" under l's own argv
	}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "TestX", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	tr := testsRunning{Language: l, script: "printf 'e wrapper\\n' > report"}

	set, problem := SetBy(l, NewSelection(tr, c, root, SelectionFacts{Map: cov}), c, parseStatus("e"), root, ".", nil, []string{"add"})

	if ids := setIDs(set); problem != "" || len(ids) != 1 || !strings.HasPrefix(ids[0], "TestX-") || slices.Contains(ids, "plain") {
		t.Errorf("set %v, problem %q; want TestX's run, the choosing run missing the plain run's report", ids, problem)
	}
}
