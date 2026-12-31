package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetPassOnePathWrapper through SetBy (#1362): the pass-one run line
// says path=wrapper for the mutation tool's own run (#1090).
func TestSetByPassOnePathWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	l := resolving{fingerprinted: fingerprinted{}}
	tool := funcsRun{runs: filepath.Join(t.TempDir(), "runs")}

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"}); problem != "" {
		t.Fatal(problem)
	}

	lines := preambleRunLines(t, c.Metrics)
	if len(lines) != 1 || lines[0]["path"] != "wrapper" {
		t.Errorf("pass 1 run path = %v; want wrapper", lines[0]["path"])
	}
}

// TestSetPassOneRunsTheHelper through SetBy (#1362): with PassOne on and
// the language a passOner, the helper runs and its report is read (#1090).
func TestSetByPassOneRunsTheHelper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "printf 'e e1\\nk k1\\n' > report"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A", "B"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want the helper's survivor e1", setIDs(set), problem)
	}
	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "helper" {
		t.Errorf("pass 1 run path = %v; want helper", lines)
	}
}

// TestSetPassOneHelperProblem through SetBy (#1362): a helper run that
// fails surfaces its own problem (#1090).
func TestSetByPassOneHelperProblem(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	_, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if !strings.Contains(problem, "exit 3") {
		t.Errorf("problem %q; want the helper's own failure", problem)
	}
}

// TestSetPassOneOffUsesWrapper through SetBy (#1362): PassOne off keeps a
// passOner language on the wrapper path (#1090).
func TestSetByPassOneOffUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute} // PassOne off
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	tool := funcsRun{runs: filepath.Join(dir, "runs")}

	_, problem := setByAnswering(l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); problem != "" || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v, problem %q; want wrapper, the helper not run", lines, problem)
	}
}

// TestSetPassOneAllStoredUsesWrapper through SetBy (#1362): a run whose
// every shard is stored returns the stored result on the wrapper path and
// never starts the helper (#1090).
func TestSetByPassOneAllStoredUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(git.Adapter{}, c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := l.Mutation(".", []string{"A"})
		return append(argv, "pass-one helper fp")
	}, []byte("e e1\nk k1\n"))

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	lines := preambleRunLines(t, c.Metrics)
	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("set %v, problem %q, path %v; want e1 on the wrapper, the helper not started for an all-stored run", setIDs(set), problem, lines)
	}
}

// TestSetPassOneGateNeedsPassOne through SetBy (#1362): a passOner with a
// preamble but PassOne off stays on the wrapper (#1090).
func TestSetByPassOneGateNeedsPassOne(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := preparingPassOne{base, resolveRun{script: "exit 3"}}
	c := runner.Config{MutationTimeout: time.Minute} // PassOne off
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v; want wrapper, PassOne off keeps even a passOner on the wrapper", lines)
	}
}

// TestSetPassOneGateNeedsPassOner through SetBy (#1362): a language that is
// not a passOner stays on the wrapper with a preamble and PassOne on (#1090).
func TestSetByPassOneGateNeedsPassOner(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")

	SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v; want wrapper, a non-passOner stays on the wrapper with PassOne on", lines)
	}
}

// TestSetPassOneResolvesErrored through SetBy (#1362): the helper's errored
// mutants are resolved through the original mutator (#1090).
func TestSetByPassOneResolvesErrored(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	base := resolving{fingerprinted: fingerprinted{}, reruns: map[string]string{"u1": "echo 'e u1' > report"}, runs: filepath.Join(dir, "runs")}
	l := preparingPassOneResolver{base, resolveRun{script: "printf 'u u1\\nk k1\\n' > report"}, "echo 1 > pre"}
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}

	survived, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(survived), []string{"u1"}) {
		t.Errorf("survived %q, problem %q; want u1, the helper's errored mutant resolved by its rerun", setIDs(survived), problem)
	}
}

// TestSetPassOneStoresTheReport through SetBy (#1362): the helper stores
// its report under the package's own key (#1099), so a repeat check takes
// it and two packages do not collide.
func TestSetByPassOneStoresTheReport(t *testing.T) {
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
		if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A", "B"}); problem != "" {
			t.Fatal(problem)
		}
	}
	if _, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, "sub", nil, []string{"A", "B"}); problem != "" {
		t.Fatal(problem) // a second package: its own key, so its own run
	}

	if b, err := os.ReadFile(runs); err != nil || strings.Count(string(b), "x") != 2 {
		t.Errorf("helper runs %q (err %v); want two, once per package", b, err)
	}
	if lines := preambleRunLines(t, c.Metrics); len(lines) == 0 || lines[0]["path"] != "helper" || lines[0]["shards"] != float64(1) {
		t.Errorf("first pass 1 run %v; want the helper on one shard", lines)
	}
}

// TestSetPassOneKeyHasFingerprint through SetBy (#1362): the helper's store
// key carries its fingerprint (#1099).
func TestSetByPassOneKeyHasFingerprint(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	dir := t.TempDir()
	argvs, log := filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	l := fingerprintingPassOne{preparingPassOne{base, resolveRun{script: "exit 3"}}, "fp7"}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	c.Outcomes.Start(git.Adapter{}, c).PutReport(nil, func(func([]lang.Unit) time.Duration) []string {
		argv, _ := l.Mutation(".", []string{"A"})
		return append(argv, "pass-one helper fp7")
	}, []byte("e e1\nk k1\n"))

	set, problem := setByAnswering(l, plainSelection(l, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(set), []string{"e1"}) {
		t.Errorf("set %v, problem %q; want e1 from the store, the helper not run", setIDs(set), problem)
	}
}

// TestSetPassOneNonPassOnerUsesWrapper through SetBy (#1362): PassOne on
// but the language not a passOner stays on the wrapper path (#1090).
func TestSetByPassOneNonPassOnerUsesWrapper(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute, PassOne: true}
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	l := resolving{fingerprinted: fingerprinted{}} // not a passOner
	tool := funcsRun{runs: filepath.Join(t.TempDir(), "runs")}

	_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, []string{"A"})

	if lines := preambleRunLines(t, c.Metrics); problem != "" || len(lines) == 0 || lines[0]["path"] != "wrapper" {
		t.Errorf("path %v, problem %q; want wrapper for a non-passOner language", lines, problem)
	}
}
