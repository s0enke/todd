package mutation

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// preparingPassOne is a preparing toy that is also a passOner: its PassOne
// returns helper, the mutator the pass-one sub-path runs instead of the tool's
// own run. It embeds preparing so it keeps the preamble and resolve the
// sub-path relies on.
type preparingPassOne struct {
	preparing
	helper lang.Language
}

func (p preparingPassOne) PassOne([]byte, time.Duration, string, map[string]string, bool) lang.Language {
	return p.helper
}

func (p preparingPassOne) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Tests != nil {
		return p.helper.(interface {
			WithSelection([]string, time.Duration) lang.Language
		}).WithSelection(run.Tests, run.Limit)
	}
	return p.helper
}

func (preparingPassOne) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (preparingPassOne) PassOneFingerprint() string { return "fp" }

// The pass-one run line says which executor ran the pass: path=wrapper for the
// mutation tool's own run (#1090).
func TestSetPassOnePathWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	l := resolving{fingerprinted: fingerprinted{}}
	tool := funcsRun{runs: filepath.Join(t.TempDir(), "runs")}

	if _, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) != 1 || lines[0]["path"] != "wrapper" {
		t.Errorf("pass 1 run path = %v; want wrapper", lines[0]["path"])
	}
}

// With PassOne on and the language a passOner, the pass-one sub-path runs the
// helper its PassOne returns, not the tool's own run, and reads the helper's
// report (#1090). The run line says path=helper.
func TestSetPassOneRunsTheHelper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	set, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A", "B"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want the helper's survivor e1", setIDs(set), problem)
	}
	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "helper" {
		t.Errorf("pass 1 run path = %v; want helper", lines)
	}
}

// A helper run that fails surfaces its own problem from the sub-path (#1090),
// not a parse error of the empty report it did not write.
func TestSetPassOneHelperProblem(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if !strings.Contains(problem, "exit 3") {
		t.Errorf("problem %q; want the helper's own failure", problem)
	}
}

// PassOne off keeps even a passOner language on the wrapper path (#1090): its
// helper, which would error here, does not run.
func TestSetPassOneOffUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute} // PassOne off
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	tool := funcsRun{runs: filepath.Join(dir, "runs")}

	_, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); problem != "" || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v, problem %q; want wrapper, the helper not run", lines, problem)
	}
}

// A run whose every shard is stored returns the stored result on the wrapper
// path and never starts the helper (#1090): all shards a store hit means
// len(run)==0, so preambled runs no preamble and pre is nil. The gate's
// pre != nil keeps it on the wrapper; without that conjunct a plain passOner
// would start the helper, which errors here, with no preamble baseline.
func TestSetPassOneAllStoredUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := l.Mutation(".", []string{"A"})
		return append(argv, "pass-one helper fp") // the helper's own key, under which the sub-path stores (#1099)
	}, []byte("e e1\nk k1\n")) // the one shard, stored

	set, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	lines := preambleRunLines(t, c.Metrics)
	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("set %v, problem %q, path %v; want e1 on the wrapper, no problem — the helper not started for an all-stored run", setIDs(set), problem, lines)
	}
}

// A passOner with a preamble but PassOne off stays on the wrapper (#1090): the
// c.PassOne conjunct of the gate keeps it off. The sibling GateNeedsPassOner
// test holds c.PassOne on, so between them each of the two conjuncts is pinned.
func TestSetPassOneGateNeedsPassOne(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute} // PassOne off
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v; want wrapper — PassOne off keeps even a plain passOner on the wrapper", lines)
	}
}

// A mutator that is not a passOner stays on the wrapper with a preamble and
// PassOne on (#1090): the isPassOner conjunct of the gate keeps it off.
func TestSetPassOneGateNeedsPassOner(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v; want wrapper — a non-passOner stays on the wrapper even plain with PassOne on", lines)
	}
}

// preparingPassOneResolver is a resolving toy that is also a Preparer and a
// passOner: it embeds resolving (its rerun runs reruns[id], so a rerun can make
// a mutant survive), adds a preamble that only writes the pre file, and a
// PassOne returning helper. It is the new test's own fake, embedding resolving
// rather than changing it.
type preparingPassOneResolver struct {
	resolving
	helper lang.Language
	pre    string
}

func (p preparingPassOneResolver) Preamble(argv []string) ([]string, string) {
	return append([]string{"sh", "-c", p.pre}, argv...), "pre"
}

func (preparingPassOneResolver) Times([]byte) (time.Duration, time.Duration, error) {
	return time.Second, time.Second, nil
}

func (p preparingPassOneResolver) PassOne([]byte, time.Duration, string, map[string]string, bool) lang.Language {
	return p.helper
}

func (p preparingPassOneResolver) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Tests != nil {
		return p.helper.(interface {
			WithSelection([]string, time.Duration) lang.Language
		}).WithSelection(run.Tests, run.Limit)
	}
	return p.helper
}

func (preparingPassOneResolver) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (preparingPassOneResolver) PassOneFingerprint() string { return "fp" }

// Mutation names the report file resolving.Rerun writes to ("report"), so the
// sub-path's rerun of the helper's errored mutant reads the file the rerun
// produced rather than the embedded toy's own report name.
func (preparingPassOneResolver) Mutation(string, []string) ([]string, string) {
	return []string{"true"}, "report"
}

// The sub-path resolves the helper's errored mutants through the original
// mutator (#1090): a mutant the helper could not judge ('u') reruns alone, and
// a rerun that lets it survive turns it into a survivor the set reports.
func TestSetPassOneResolvesErrored(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := resolving{fingerprinted: fingerprinted{}, reruns: map[string]string{"u1": "echo 'e u1' > report"}, runs: filepath.Join(dir, "runs")}
	l := preparingPassOneResolver{base, resolveRun{script: "printf 'u u1\\nk k1\\n' > report"}, "echo 1 > pre"}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	survived, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(survived), []string{"u1"}) {
		t.Errorf("survived %q, problem %q; want u1, the helper's errored mutant resolved by its rerun", setIDs(survived), problem)
	}
}

// A selecting mutator now reaches the helper with PassOne on (#1102): the type
// gate is gone, so the sub-path runs l's pass one, not the wrapper's pick. The
// helper's survivor is the set; the pick, consulted only for the listing and a
// selection it does not carry here, does not run.
func TestSetPassOneSelectingRunsTheHelper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "printf 'e helper\\nk k1\\n' > report"}}
	tool := newSelecting(l, func(string, []string) lang.Language {
		return resolveRun{script: "printf 'e wrapper\\n' > report"}
	})
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"helper"}) {
		t.Errorf("set %v, problem %q; want the helper's survivor, not the wrapper's", setIDs(set), problem)
	}
}

// testsRunning is a TestsMutator toy whose mutation run writes a fixed report.
// It is a different type from the passOner language, so the type gate keeps a
// TestsRunning mutator on the wrapper.
type testsRunning struct {
	lang.Language
	script string
}

func (r testsRunning) TestsMutation(string, []string, []string, time.Duration) ([]string, string) {
	return []string{"sh", "-c", r.script}, "report"
}

// The helper sub-path stores its report in the outcome cache under the
// package's own key (#1099): a second check of the same tree takes the stored
// report and does not run the helper again, and two packages share one store
// without colliding. The helper is one run of the whole package, so its run
// line names one shard. The helper's script logs an "x" per run to runs; before
// #1099 the sub-path returned without storing, so every check reran the helper.
func TestSetPassOneStoresTheReport(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	runs := filepath.Join(dir, "runs")
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "echo x >> " + runs + "; printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

	for pass := 0; pass < 2; pass++ { // one package, twice: the second is a store hit
		if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A", "B"}); problem != "" {
			t.Fatal(problem)
		}
	}
	if _, problem := Set(l, l, c, parseStatus("e"), root, "sub", nil, []string{"A", "B"}); problem != "" {
		t.Fatal(problem) // a second package: its own key, so its own run
	}

	if b, err := os.ReadFile(runs); err != nil || strings.Count(string(b), "x") != 2 {
		t.Errorf("helper runs %q (err %v); want two — once per package, the repeat check served from the store", b, err)
	}
	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "helper" || lines[0]["shards"] != float64(1) {
		t.Errorf("first pass 1 run %v; want the helper on one shard", lines)
	}
}

// fingerprintingPassOne is a passOner that also fingerprints its embedded
// helper source (#1099): PassOneFingerprint goes into the sub-path's store key,
// so a report an older helper wrote is not reused. Its own fake, embedding
// preparingPassOne.
type fingerprintingPassOne struct {
	preparingPassOne
	fp string
}

func (p fingerprintingPassOne) PassOneFingerprint() string { return p.fp }

// The sub-path's store key carries the helper's fingerprint (#1099): a report
// stored under the key with the fingerprint is a hit, so the helper does not
// run. Without the fingerprint in the key the pre-stored report would be missed
// and the helper, which errors here, would run.
func TestSetPassOneKeyHasFingerprint(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := fingerprintingPassOne{preparingPassOne{base, resolveRun{script: "exit 3"}}, "fp7"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := l.Mutation(".", []string{"A"})
		return append(argv, "pass-one helper fp7")
	}, []byte("e e1\nk k1\n"))

	set, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want e1 from the store, the helper not run — the fingerprint keys the report", setIDs(set), problem)
	}
}

// selectingRun is a resolveRun that also takes a selection (#1102): WithSelection
// rewrites its script to report an id built from the tests and the limit, so a
// run shows the selection reached the helper. Its own fake, embedding resolveRun.
type selectingRun struct {
	resolveRun
}

func (r selectingRun) WithSelection(tests []string, limit time.Duration) lang.Language {
	r.script = "printf 'e " + strings.Join(tests, "+") + "-" + limit.String() + "\\n' > report"
	return r
}

// A TestsRunning mutator now reaches the helper with PassOne on (#1102), with
// the tests and limit it carries handed to the helper's run (#497, #1066): the
// helper's survivor names them, so the selection reached it, not the wrapper.
func TestSetPassOneTestsRunningRunsTheHelper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e all\\n' > report"}}}
	wrapper := testsRunning{script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: wrapper, t: wrapper, tests: []string{"TestX"}, limit: time.Second}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"TestX-1s"}) {
		t.Errorf("set %v, problem %q; want the helper's survivor TestX-1s, the selection applied", setIDs(set), problem)
	}
}

// The helper's store key is the mutator's own mutation argv (#1102): a plain run
// and a test-selecting run of the same package, l and files share no stored
// report, because their argvs differ. The plain run stores first; the selecting
// run, keyed on its own argv, misses it and runs its own helper with the
// selection, not the plain run's report. Keyed on l's argv, as before #1102, it
// would have taken it.
func TestSetPassOneKeyIsTheMutatorsArgv(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, selectingRun{resolveRun{script: "printf 'e plain\\n' > report"}}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem) // the plain run stores "e plain" under l's own argv
	}
	wrapper := testsRunning{script: "printf 'e wrapper\\n' > report"}
	tool := running{Language: wrapper, t: wrapper, tests: []string{"TestX"}, limit: time.Second}

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"TestX-1s"}) {
		t.Errorf("set %v, problem %q; want TestX-1s — the selecting run misses the plain run's report and runs its own", setIDs(set), problem)
	}
}

// List only enumerates mutants and runs no preamble, so even with PassOne on
// and the language a passOner it lists through the wrapper (#1090): the sub-path
// needs the preamble's baseline, which List does not run. The helper here would
// error if the sub-path ran it.
func TestListPassOneLists(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	if _, problem := List(l, c, root, nil, ".", nil); problem != "" {
		t.Errorf("List problem %q; want none — List lists through the wrapper, not the helper", problem)
	}
}

// PassOne on but the language not a passOner stays on the wrapper path (#1090):
// the helper needs the language's own pass-one adapter.
func TestSetPassOneNonPassOnerUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	l := resolving{fingerprinted: fingerprinted{}} // not a passOner
	tool := funcsRun{runs: filepath.Join(t.TempDir(), "runs")}

	_, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); problem != "" || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v, problem %q; want wrapper for a non-passOner language", lines, problem)
	}
}

// statsReporting is a passOner that reports its helper's per-package stats
// (#1092, #1118), so the sub-path has counts to log. It embeds preparingPassOne
// for the rest.
type statsReporting struct {
	preparingPassOne
	stats lang.PassOneStats
}

func (s statsReporting) PassOneStats([]byte) lang.PassOneStats { return s.stats }

// On the helper path the sub-path logs a "pass 1 stats" line with the package
// and the counts the language reports (#1092, #1118, #1119), so todd's metrics
// carry the helper's reruns, own-build fallbacks, whole-package fallback,
// type-check removals, the type check's wall time and its problem when it could
// not run, per package, plus one "pass 1 type-check removed" line naming each
// removed mutant by file, line and mutator.
func TestSetPassOneLogsStats(t *testing.T) {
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
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if len(lines) != 1 || lines[0]["package"] != "." || lines[0]["reruns"] != float64(2) || lines[0]["ownBuilds"] != float64(1) || lines[0]["wholeFallback"] != true || lines[0]["typeCheckRemoved"] != float64(3) || lines[0]["typeCheckMs"] != float64(5) || lines[0]["typeCheckProblem"] != "todd: cannot type-check calc: boom" {
		t.Errorf("pass 1 stats lines = %v; want one for package . with reruns 2, ownBuilds 1, wholeFallback true, typeCheckRemoved 3, typeCheckMs 5, typeCheckProblem set", lines)
	}

	removed := metricsNamed(t, c.Metrics, "pass 1 type-check removed")
	want := []map[string]any{
		{"package": ".", "file": "calc/calc.go", "line": float64(4), "mutator": "statement/remove", "id": "r1"},
		{"package": ".", "file": "calc/calc.go", "line": float64(7), "mutator": "loop/condition", "id": "r2"},
	}
	if len(removed) != len(want) {
		t.Fatalf("pass 1 type-check removed lines = %v; want one per removed mutant (%d)", removed, len(want))
	}
	for i, w := range want {
		for k, v := range w {
			if removed[i][k] != v {
				t.Errorf("removed[%d][%q] = %v; want %v", i, k, removed[i][k], v)
			}
		}
	}
}

// The "pass 1 stats" line carries the package's pass-one wall time in ms, from
// core's clock around the helper's run (#1164): the helper's run here sleeps
// 200 ms.
func TestSetPassOneLogsStatsMs(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := statsReporting{preparingPassOne{base, resolveRun{script: "sleep 0.2; printf 'e e1\\nk k1\\n' > report"}}, lang.PassOneStats{}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	if _, problem := Set(l, l, c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := metricsNamed(t, c.Metrics, "pass 1 stats")
	if ms, _ := lines[0]["ms"].(float64); len(lines) != 1 || ms < 200 {
		t.Errorf("pass 1 stats lines = %v; want one with ms >= 200, the helper's run", lines)
	}
}

// metricsNamed are the metrics lines of the file at path whose msg is the
// given one.
func metricsNamed(t *testing.T, path, msg string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if m["msg"] == msg {
			out = append(out, m)
		}
	}
	return out
}
