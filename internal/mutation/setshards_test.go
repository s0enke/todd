package mutation

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// shardResolving is a resolving toy whose rerun logs the argv it reruns to
// the file argvs and kills the mutant.
type shardResolving struct {
	resolving
	argvs string
}

func (r shardResolving) Rerun(argv []string, id string) []string {
	return []string{"sh", "-c", fmt.Sprintf("echo %q >> %s; echo 'k %s' > report", strings.Join(argv, " "), r.argvs, id)}
}

// Planned: a mutant's run is this fake's Rerun; shardResolving has no
// preamble. Its own, so it reruns through its Rerun, not resolving's.
func (r shardResolving) Planned(argv []string, run lang.MutationRun) []string {
	if run.Mutant != "" {
		return r.Rerun(argv, run.Mutant)
	}
	return argv
}

// funcsRun is a mutation run of funcs that logs them, comma-joined, to the
// file runs and reports each function's mutant escaped, but U's
// unconfirmed (beside a killed one, so not every mutant errored).
type funcsRun struct {
	lang.Language
	runs string
}

func (f funcsRun) Mutation(_ string, funcs []string) ([]string, string) {
	script := fmt.Sprintf("echo %s >> %s; ", strings.Join(funcs, ","), f.runs)
	for _, fn := range funcs {
		if fn == "U" {
			script += "echo 'u U' >> report; echo 'k Uk' >> report; "
			continue
		}
		script += fmt.Sprintf("echo 'e %s' >> report; ", fn)
	}
	return []string{"sh", "-c", script}, "report"
}

// A package's functions split across up to GOMAXPROCS mutation runs at
// once when the adapter reruns unconfirmed mutants alone (#754): load can
// only cost a rerun there, never fake a kill (Q106). Their mutants merge;
// each shard is stored on its own, so the next check runs none; an
// unconfirmed mutant reruns with its own shard's run. Any other adapter
// runs the package's functions in one run.
func TestSetShardsFunctions(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	funcs := []string{"A", "B", "C", "D", "U"}
	dir := t.TempDir()
	runs, argvs := filepath.Join(dir, "runs"), filepath.Join(dir, "argvs")
	l := shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}
	tool := funcsRun{runs: runs}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	n := min(runtime.GOMAXPROCS(0), len(funcs))
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		survived, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, funcs)

		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "D"}) {
			t.Errorf("check %d: survived %q, problem %q; want A, B, C, D", check, got, problem)
		}
	}
	b, _ := os.ReadFile(runs)
	shards := strings.Fields(string(b))
	var all []string
	for _, s := range shards {
		all = append(all, strings.Split(s, ",")...)
	}
	slices.Sort(all)
	if len(shards) != n || !slices.Equal(all, funcs) {
		t.Errorf("runs %q, want %d covering each of %q once, in the first check only", shards, n, funcs)
	}
	reran, _ := os.ReadFile(argvs)
	var ofU string
	for _, s := range shards {
		if slices.Contains(strings.Split(s, ","), "U") {
			ofU = s
		}
	}
	if want, _ := tool.Mutation(".", strings.Split(ofU, ",")); string(reran) != strings.Join(want, " ")+"\n" {
		t.Errorf("rerun of U: %q, want its shard's run %q", reran, want)
	}

	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	unreadable := func([]byte) ([]lang.Mutant, error) { return nil, fmt.Errorf("unreadable") }
	if _, problem := Set(l, tool, c, unreadable, root, ".", nil, funcs); problem != "todd could not read the mutation report (unreadable)" {
		t.Errorf("a stored report that does not read: problem %q", problem)
	}

	one := filepath.Join(t.TempDir(), "runs")
	c.Outcomes = nil
	if _, problem := Set(fingerprinted{}, funcsRun{runs: one}, c, func([]byte) ([]lang.Mutant, error) { return nil, nil }, root, ".", nil, funcs); problem != "" {
		t.Fatal(problem)
	}
	if b, _ := os.ReadFile(one); strings.TrimSpace(string(b)) != "A,B,C,D,U" {
		t.Errorf("not a resolver: runs %q, want one of A,B,C,D,U", b)
	}
}
