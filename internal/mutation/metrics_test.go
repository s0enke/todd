package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Each pass-2 mutant that meets tests gets a metrics line: where it is, how
// many units it met, whether it survived, the test that detected it and how
// long its runs took, so the survivors that cost the most runs can be named
// (#402), and the hook can point at a unit test to write (#250).
func TestPass2MutantMetricsLine(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tsub 5 3\n}\n",
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	mutants := []lang.Mutant{
		{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: "m2"},
		{File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n", ID: "m5"},
	}

	if _, problem := SurvivingAllTests(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": calc}, mutants); problem != "" {
		t.Fatal(problem)
	}

	f, err := os.Open(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	got := map[int]bool{}  // line -> survived
	by := map[int]string{} // line -> its ID, the package and test that detected it
	for d := json.NewDecoder(f); d.More(); {
		var rec struct {
			Msg, File, Mutator, Package, Test string
			ID                                string
			Line, Units                       int
			Survived                          bool
			Ms                                *int64
		}
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg != "pass 2 mutant" {
			continue
		}
		if rec.File != "calc.toy" || rec.Mutator != "statement/remove" || rec.Units != 1 || rec.Ms == nil || *rec.Ms <= 0 {
			t.Errorf("line %+v, want calc.toy, statement/remove, 1 unit and ms > 0 (a run takes time)", rec)
		}
		got[rec.Line] = rec.Survived
		by[rec.Line] = rec.ID + " " + rec.Package + " " + rec.Test
	}
	if len(got) != 2 || got[2] || !got[5] {
		t.Errorf("pass 2 mutant lines (line -> survived) %v, want 2 detected and 5 survived", got)
	}
	if by[2] != "m2 . test_add" || by[5] != "m5  " {
		t.Errorf("detected by (line -> ID package test) %q, want m2 by test_add and m5 by none", by)
	}
}

// A pass-2 run is stored (#349, Q74): the same pass in the next check takes
// it from the outcome store, runs no mutant and logs a stored run.
func TestPass2RunStoredLogsStoredRun(t *testing.T) {
	t.Parallel()
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 60*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	pass := func() { // a new check's pass 2 on m
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: failing{}, Root: root}
		left, problem := SurvivingAllTests(base.MapsFor, base.Kept, git.Adapter{}, failing{}, c, root, map[string]string{"calc.toy": calc}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none: test_add detects the mutant", left, problem)
		}
	}
	pass()
	ran := failedRuns(t, c.Metrics) // the mutant's run fails: test_add detects it

	pass()

	if n := failedRuns(t, c.Metrics) - ran; ran == 0 || n != 0 {
		t.Errorf("second check: %d mutant runs (first: %d), want none: the first's run is stored", n, ran)
	}
	f, err := os.Open(c.Metrics)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	stored := 0
	for d := json.NewDecoder(f); d.More(); {
		var rec struct{ Msg string }
		if err := d.Decode(&rec); err != nil {
			t.Fatal(err)
		}
		if rec.Msg == "stored run" {
			stored++
		}
	}
	if stored == 0 {
		t.Error("no stored run logged, want the second check's")
	}
}
