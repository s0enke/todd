// Package passonererun holds the both-paths contract for the helper's timeout
// rerun (#1092). It is its own package so its first-test-file edit takes todd's
// fast path (#139, Q56): the test drives a mutation run against a real timeout
// on each path and is too costly to mutate under the check's deadline.
package passonererun

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// Count has one never-terminating mutant: statement/remove of c++ leaves the
// loop spinning (mutago's noop, _ = c, still compiles). Its other loop mutants
// end at once — loop/condition and the comparison and negation of c < n all
// stop the loop — and the numbers mutants on the 0 in c := 0 return n
// unchanged, so they survive. So the package has exactly one timeout mutant to
// rerun, a killed set, and a survivor set.
//
// The helper and the wrapper reach that mutant the same way (#1092) and kill
// it. On the wrapper path mutago errors the timeout — todd-exec turns a
// 124/>=128 exit into exit 4 — and todd's resolved() reruns it once alone; on
// the helper path the helper reruns it once alone in-process. So under
// TODD_PASS_ONE=helper the killed set and the survivor set are the same as
// without it, and the helper's "pass 1 stats" metric reports at least one
// rerun, which no wrapper run reports.
//
// A "slow under load" mutant could not stand in for the loop mutant on both
// paths: each Report runs in its own shadow (ShadowWith, removed on return), so
// the wrapper's rerun starts from a fresh shadow and a marker written on the
// first run is gone. The loop mutant times out on every run regardless.
//
// Each run gets its own temp cache dir. It keeps the store out of the real one
// the guard uses, and it keeps the two runs apart: the outcome store does not
// key on TODD_PASS_ONE (by design — the contract is that the reports agree),
// and both runs use the same root and the wrapper mutator's command, so a
// shared store would let the helper run reuse the wrapper run's report, skip
// the helper path, and never rerun. Within a run the cache still lets the
// wrapper path's two Set calls share one run (the survivor call reads the
// stored report); the helper path returns before it stores a report
// (mutation.go), so its two calls each run the helper until #1099 stores there.
func TestRerunMatchesTheWrapper(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":      "package calc\n\nfunc Count(n int) int {\n\tc := 0\n\tfor c < n {\n\t\tc++\n\t}\n\treturn c\n}\n",
		"calc/calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestCount(t *testing.T) {\n\tif Count(3) != 3 {\n\t\tt.Fatal(\"Count\")\n\t}\n}\n",
	})
	l := golang.Go{}
	metrics := filepath.Join(t.TempDir(), "metrics.jsonl")
	run := func(env []string) (killed, survived map[lang.Mutant]bool) {
		t.Helper()
		c := runner.ConfigFrom(env)
		c.Cache = t.TempDir()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		set := func(parse func([]byte) ([]lang.Mutant, error)) map[lang.Mutant]bool {
			out, problem := mutation.Set(l, l, c, parse, root, "calc", nil, nil)
			if problem != "" {
				t.Fatal(problem)
			}
			return out
		}
		return set(l.ParseMutation), set(l.ParseSurvivors)
	}
	killedOff, survOff := run([]string{"TODD_PASS_ONE=wrapper", "GOFLAGS="})
	killedOn, survOn := run([]string{"TODD_PASS_ONE=helper", "TODD_METRICS=" + metrics, "GOFLAGS="})

	if !maps.Equal(killedOff, killedOn) {
		t.Errorf("killed differ: wrapper %v, helper %v", ids(killedOff), ids(killedOn))
	}
	if !maps.Equal(survOff, survOn) {
		t.Errorf("survivors differ: wrapper %v, helper %v", ids(survOff), ids(survOn))
	}
	if len(killedOn) == 0 || len(survOn) == 0 {
		t.Fatalf("want both a killed and a surviving mutant; killed %d, survived %d", len(killedOn), len(survOn))
	}
	if n := reruns(t, metrics); n < 1 {
		t.Errorf("helper logged %d reruns; want at least one, so a timeout was really rerun", n)
	}
}

// ids lists a mutant set's mutator-and-id pairs, sorted, for a failure message.
func ids(set map[lang.Mutant]bool) []string {
	out := make([]string, 0, len(set))
	for m := range set {
		out = append(out, m.Mutator+" "+m.ID)
	}
	slices.Sort(out)
	return out
}

// reruns is the largest rerun count the helper logged to the metrics file, or
// -1 if it logged no pass-one rerun line.
func reruns(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	n := -1
	for d := json.NewDecoder(bytes.NewReader(b)); d.More(); {
		var m map[string]any
		if err := d.Decode(&m); err != nil {
			t.Fatal(err)
		}
		if r, ok := m["reruns"].(float64); ok && m["msg"] == "pass 1 stats" && int(r) > n {
			n = int(r)
		}
	}
	return n
}
