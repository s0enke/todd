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
	tool := funcsRun{runs: filepath.Join(dir, "runs")}

	set, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A", "B"})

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
	tool := funcsRun{runs: filepath.Join(dir, "runs")}

	_, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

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

func (preparingPassOneResolver) Prepare([]byte) (func([]string) []string, time.Duration, error) {
	return func(argv []string) []string { return argv }, time.Second, nil
}

func (p preparingPassOneResolver) PassOne([]byte, time.Duration, string, map[string]string, bool) lang.Language {
	return p.helper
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
	tool := resolveRun{script: "true"}

	survived, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, []string{"A"})

	if problem != "" || !slices.Equal(setIDs(survived), []string{"u1"}) {
		t.Errorf("survived %q, problem %q; want u1, the helper's errored mutant resolved by its rerun", setIDs(survived), problem)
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
