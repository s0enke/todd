package mutation

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// TestSetRunsOnePreamble through SetBy (#1362): a package's pass-one runs
// share one preamble (#974), the store keeps the runs unprepared, a listing
// runs no preamble, and a preamble that fails or does not read is the
// problem.
func TestSetByRunsOnePreamble(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	funcs := []string{"A", "B", "C", "D", "U"}
	dir := t.TempDir()
	runs, argvs, log := filepath.Join(dir, "runs"), filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	tool := funcsRun{runs: runs}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	var heard domaineventtest.Memory
	c.Events = &heard
	n := min(runtime.GOMAXPROCS(0), len(funcs))
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		survived, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, funcs)

		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "D"}) {
			t.Errorf("check %d: survived %q, problem %q; want A, B, C, D", check, got, problem)
		}
	}
	if _, problem := List(git.Adapter{}, l, c, root, nil, ".", nil); problem != "" {
		t.Fatal(problem)
	}

	b, _ := os.ReadFile(runs)
	shards := strings.Fields(string(b))
	var preambles, prepared, want []string
	runOf := map[string]bool{}
	for _, s := range shards {
		argv, _ := tool.Mutation(".", strings.Split(s, ","))
		runOf[strings.Join(argv, " ")] = true
		want = append(want, strings.Join(argv, " "))
		if slices.Contains(strings.Split(s, ","), "U") {
			want = append(want, strings.Join(l.Rerun(argv, "U"), " "))
		}
	}
	b, _ = os.ReadFile(log)
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if kind, argv, _ := strings.Cut(line, " "); kind == "preamble" {
			preambles = append(preambles, argv)
		} else {
			prepared = append(prepared, argv)
		}
	}
	if len(shards) != n || len(preambles) != 1 || !runOf[preambles[0]] {
		t.Errorf("%d runs, preambles %q; want %d runs in the first check only, one preamble of a shard's run", len(shards), preambles, n)
	}
	slices.Sort(prepared)
	slices.Sort(want)
	if !slices.Equal(prepared, want) {
		t.Errorf("prepared runs %q, want each shard's and U's rerun %q", prepared, want)
	}
	planned := plannedRuns(t, &heard)
	if len(planned) < 2 || planned[0].Preamble == nil || planned[0].Preamble.Own != 7*time.Millisecond || planned[1].Preamble != nil {
		t.Errorf("planned runs %+v; want the preamble with its own 7 ms in the first, none when all were stored", planned)
	}

	for _, c2 := range []struct{ script, want string }{
		{"exit 3", "the mutation tool failed (exit 3)"},
		{"echo seven > pre", "todd could not read the mutation preamble ("},
	} {
		c.Outcomes = nil
		broken := preparing{l.shardResolving, log, c2.script}
		if _, problem := SetBy(runwire.Broker, git.Adapter{}, broken, plainSelection(tool, c, root), c, parseStatus("e"), root, ".", nil, funcs); !strings.HasPrefix(problem, c2.want) {
			t.Errorf("preamble %q: problem %q, want %q…", c2.script, problem, c2.want)
		}
	}
}
