package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestSetPassOneLogsStats through SetBy (#1362): on the helper path a
// PassOneStatsRead event carries the package and the language's counts, and a
// MutantRemovedByTypeCheck event names each removed mutant (#1092,
// #1118, #1119).
func TestSetByPassOneLogsStats(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{
		Reruns: 2, OwnBuilds: 1, WholeFallback: true, TypeCheckRemoved: 3, TypeCheckMs: 5,
		TypeCheckProblem: "todd: cannot type-check calc: boom",
		TypeCheckRemovedMutants: []lang.PassOneRemoved{
			{File: "calc/calc.go", Line: 4, Mutator: "statement/remove", ID: "r1"},
			{File: "calc/calc.go", Line: 7, Mutator: "loop/condition", ID: "r2"},
		},
	}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	stats := eventsOf[domainevent.PassOneStatsRead](&heard)
	if len(stats) != 1 || stats[0].Package != "." || stats[0].Reruns != 2 || stats[0].OwnBuilds != 1 || !stats[0].WholeFallback || stats[0].TypeCheckRemoved != 3 || stats[0].TypeCheckMs != 5 || stats[0].TypeCheckProblem != "todd: cannot type-check calc: boom" {
		t.Errorf("PassOneStatsRead events = %+v; want one for package . with Reruns 2, OwnBuilds 1, WholeFallback true, TypeCheckRemoved 3, TypeCheckMs 5, TypeCheckProblem set", stats)
	}

	removed := eventsOf[domainevent.MutantRemovedByTypeCheck](&heard)
	want := []domainevent.MutantRemovedByTypeCheck{
		{Package: ".", File: "calc/calc.go", Line: 4, Mutator: "statement/remove", ID: "r1"},
		{Package: ".", File: "calc/calc.go", Line: 7, Mutator: "loop/condition", ID: "r2"},
	}
	if !slices.Equal(removed, want) {
		t.Errorf("MutantRemovedByTypeCheck events = %+v; want one per removed mutant: %+v", removed, want)
	}
}

// TestSetPassOneLogsStatsMs through SetBy (#1362): the PassOneStatsRead event
// carries the package's pass-one wall time in ms (#1164).
func TestSetByPassOneLogsStatsMs(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "sleep 0.2; printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	var heard domaineventtest.Memory
	c.Events = &heard

	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	if stats := eventsOf[domainevent.PassOneStatsRead](&heard); len(stats) != 1 || stats[0].Ms < 200 {
		t.Errorf("PassOneStatsRead events = %+v; want one with Ms >= 200, the helper's run", stats)
	}
}
