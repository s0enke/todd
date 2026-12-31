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
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetShardsFunctions through SetBy (#1362): a resolver's functions
// split across up to GOMAXPROCS runs (#754, Q106), each shard stored on its
// own, an unconfirmed mutant rerun with its own shard's run; any other
// adapter runs them in one run.
func TestSetByShardsFunctions(t *testing.T) {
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

		survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, funcs)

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
	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, unreadable, root, ".", nil, funcs); problem != "todd could not read the mutation report (unreadable)" {
		t.Errorf("a stored report that does not read: problem %q", problem)
	}

	one := filepath.Join(t.TempDir(), "runs")
	c.Outcomes = nil
	if _, problem := SetBy(runwire.Broker, git.Adapter{}, fingerprinted{}, plainSelection(funcsRun{runs: one}, c, root), c, func([]byte) ([]lang.Mutant, error) {
		return nil, nil
	}, root, ".", nil, funcs); problem != "" {
		t.Fatal(problem)
	}
	if b, _ := os.ReadFile(one); strings.TrimSpace(string(b)) != "A,B,C,D,U" {
		t.Errorf("not a resolver: runs %q, want one of A,B,C,D,U", b)
	}
}
