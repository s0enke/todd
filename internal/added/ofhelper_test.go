package added

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// helped is readsKnown with a pass-one helper. It keeps the tests of each
// helper run that todd gave a choice of tests.
type helped struct {
	readsKnown
	mu    *sync.Mutex
	tests *[][]string
}

func (h helped) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := h.readsKnown.ParseUnits(stdout)
	for i := range m.Units {
		m.Units[i].CPU = time.Second // todd starts the helper only with CPU times
	}
	return m, err
}

func (h helped) PassOneFor(run lang.PassOneRun) lang.Language {
	if run.Tests != nil {
		h.mu.Lock()
		defer h.mu.Unlock()
		*h.tests = append(*h.tests, run.Tests)
	}
	return helpedRun{h.readsKnown, run}
}

func (helped) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (helped) PassOneFingerprint() string { return "helped" }

// helpedRun is the helper's run: toy's own mutation run of the tests that
// todd gave the run or its mutants.
type helpedRun struct {
	readsKnown
	run lang.PassOneRun
}

func (r helpedRun) Mutation(dir string, funcs []string) ([]string, string) {
	tests := slices.Clone(r.run.Tests)
	for _, m := range r.run.Mutants {
		tests = append(tests, m.Tests...)
	}
	return r.TestsMutation(dir, funcs, tests, 0)
}

// The mutants of an added test's check run through the pass-one helper, with
// only tests that the tree before the edit has (#2126). So the added test is
// no part of the key of their answers: a second, different added test on the
// same base takes them from the store, and no pass one runs.
func TestOfRunsTheHelperOnceForTwoAddedTests(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	old := ". ./calc.toy\ntest_double() {\n\tdouble 2\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "double() {\n\techo $(($1 * 2))\n}\n",
		"calc_test.toy": old,
	})
	var tests [][]string
	l := helped{mu: &sync.Mutex{}, tests: &tests}
	c := runner.LoadConfig()
	c.PassOne, c.Cache, c.Metrics = true, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")

	ofDouble := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "calc.toy:2", Diff: "@@ -2 +2 @@\n-\techo $(($1 * 2))\n+:\n"}

	for _, step := range []struct {
		added string
		want  []lang.Mutant
	}{
		{"test_twice() {\n\t[ \"$(double 3)\" = 6 ]\n}\n", []lang.Mutant{ofDouble}},
		{"test_other() {\n\tdouble 4\n}\n", nil}, // checks nothing: the store has the old tests' answers, not test_twice's kill
	} {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		if kills, problem := Of(runwire.Broker, git.Adapter{}, l, c, root, "calc_test.toy", old+step.added); problem != "" || !slices.Equal(kills, step.want) {
			t.Errorf("%s: kills %v, problem %q; want %v", step.added, kills, problem, step.want)
		}
	}

	if want := [][]string{{"test_double"}}; !slices.EqualFunc(tests, want, slices.Equal) {
		t.Errorf("helper runs of the tests %v, want %v", tests, want)
	}
	if paths := passOnePaths(t, c.Metrics); !slices.Equal(paths, []string{"helper"}) {
		t.Errorf("pass 1 runs by %v, want one, by the helper", paths)
	}
	var stored []string
	for _, line := range passOneLines(t, c.Metrics) {
		stored = append(stored, strings.Fields(line)[1])
	}
	if !slices.Equal(stored, []string{"miss", "hit"}) {
		t.Errorf("answers %q, want a miss, then a hit", stored)
	}
}

// passOnePaths are the paths of the pass 1 run lines in the metrics file at
// path, in order.
func passOnePaths(t *testing.T, path string) []string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var paths []string
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg, Path string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "pass 1 run" {
			paths = append(paths, rec.Path)
		}
	}
	return paths
}
