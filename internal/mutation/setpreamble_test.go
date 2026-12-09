package mutation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// preparing is a shardResolving toy whose runs share a preamble: it logs
// "preamble <argv>" to the file log, then runs script, which leaves the
// file pre with its tests' time in ms. A prepared run logs "prepared
// <argv>" and runs argv.
type preparing struct {
	shardResolving
	log, script string
}

var _ lang.Preparer = preparing{}

func (p preparing) Preamble(argv []string) ([]string, string) {
	return append([]string{"sh", "-c", fmt.Sprintf(`printf 'preamble %%s\n' "$*" >> %s; %s`, p.log, p.script), "sh"}, argv...), "pre"
}

func (p preparing) Prepare(b []byte) (func([]string) []string, time.Duration, error) {
	ms, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, 0, err
	}
	return func(argv []string) []string {
		return append([]string{"sh", "-c", fmt.Sprintf(`printf 'prepared %%s\n' "$*" >> %s; exec "$@"`, p.log), "sh"}, argv...)
	}, time.Duration(ms) * time.Millisecond, nil
}

func (preparing) Times(b []byte) (time.Duration, time.Duration, error) {
	ms, err := strconv.Atoi(strings.TrimSpace(string(b)))
	return time.Duration(ms) * time.Millisecond, time.Duration(ms) * time.Millisecond, err
}

func (preparing) MutantList(string, []string) ([]string, string) {
	return []string{"sh", "-c", "echo 'k L1' > report"}, "report"
}

// Planned: its shardResolving's rerun, then prepared when a preamble ran.
func (p preparing) Planned(argv []string, run lang.MutationRun) []string {
	argv = p.shardResolving.Planned(argv, run)
	if run.Prepared != nil {
		prepared, _, _ := p.Prepare(run.Prepared)
		argv = prepared(argv)
	}
	return argv
}

// preambleRunLines are the pass 1 run lines of the metrics file path.
func preambleRunLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var l map[string]any
		if err := d.Decode(&l); err != nil {
			t.Fatal(err)
		}
		if l["msg"] == "pass 1 run" {
			out = append(out, l)
		}
	}
	return out
}

// A package's pass-one runs share one preamble (#974): when a shard is not
// in the store, the adapter's preamble of a shard's run runs once, before
// them; then each shard and each rerun alone runs prepared (the rerun
// after Rerun). The store keeps the runs unprepared, so the next check
// runs neither. The pass 1 run line names the preamble's time and its
// tests' time. A listing runs no preamble; one that fails or does not read
// is the problem.
func TestSetRunsOnePreamble(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	funcs := []string{"A", "B", "C", "D", "U"}
	dir := t.TempDir()
	runs, argvs, log := filepath.Join(dir, "runs"), filepath.Join(dir, "argvs"), filepath.Join(dir, "log")
	l := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, argvs}, log, "echo 7 > pre"}
	tool := funcsRun{runs: runs}
	c := runner.Config{MutationTimeout: time.Minute, Cache: t.TempDir()}
	c.Metrics = filepath.Join(dir, "metrics.jsonl")
	n := min(runtime.GOMAXPROCS(0), len(funcs))
	for check := range 2 {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		survived, problem := Set(l, tool, c, parseStatus("e"), root, ".", nil, funcs)

		if got := setIDs(survived); problem != "" || !slices.Equal(got, []string{"A", "B", "C", "D"}) {
			t.Errorf("check %d: survived %q, problem %q; want A, B, C, D", check, got, problem)
		}
	}
	if _, problem := List(l, c, root, nil, ".", nil); problem != "" {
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
	lines := preambleRunLines(t, c.Metrics)
	if len(lines) < 2 || lines[0]["preamble test ms"] != 7.0 || lines[0]["preamble ms"] == nil || lines[1]["preamble ms"] != nil || lines[1]["preamble test ms"] != nil {
		t.Errorf("pass 1 run lines %v; want the preamble's ms and tests' 7 ms in the first, neither when all were stored", lines)
	}

	for _, c2 := range []struct{ script, want string }{
		{"exit 3", "the mutation tool failed (exit 3)"},
		{"echo seven > pre", "todd could not read the mutation preamble ("},
	} {
		c.Outcomes = nil
		broken := preparing{l.shardResolving, log, c2.script}
		if _, problem := Set(broken, tool, c, parseStatus("e"), root, ".", nil, funcs); !strings.HasPrefix(problem, c2.want) {
			t.Errorf("preamble %q: problem %q, want %q…", c2.script, problem, c2.want)
		}
	}
}
