package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Each pass-2 mutant that meets tests gets a metrics line: where it is, how
// many units it met, whether it survived, the test that detected it and how
// long its runs took, so the survivors that cost the most runs can be named
// (#402), and the hook can point at a unit test to write (#250).
func TestPass2MutantMetricsLine(t *testing.T) {
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) { _ = Sub(5, 3) }\n",
	})
	c := runner.LoadConfig()
	c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
	mutants := []lang.Mutant{
		{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n", ID: "m4"},
		{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "@@ -8 +8 @@\n-\treturn a - b\n+\treturn a + b\n", ID: "m8"},
	}

	if _, problem := SurvivingAllTests(golang.Go{}, c, root, map[string]string{"calc.go": calc}, mutants); problem != "" {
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
		if rec.File != "calc.go" || rec.Mutator != "arithmetic/base" || rec.Units != 1 || rec.Ms == nil || *rec.Ms <= 0 {
			t.Errorf("line %+v, want calc.go, arithmetic/base, 1 unit and ms > 0 (a run takes time)", rec)
		}
		got[rec.Line] = rec.Survived
		by[rec.Line] = rec.ID + " " + rec.Package + " " + rec.Test
	}
	if len(got) != 2 || got[4] || !got[8] {
		t.Errorf("pass 2 mutant lines (line -> survived) %v, want 4 detected and 8 survived", got)
	}
	if by[4] != "m4 example.com/calc TestAdd" || by[8] != "m8  " {
		t.Errorf("detected by (line -> ID package test) %q, want m4 by TestAdd and m8 by none", by)
	}
}

// A pass-2 run is stored (#349, Q74): the same pass in the next check takes
// it from the outcome store, runs no mutant and logs a stored run.
func TestPass2RunStoredLogsStoredRun(t *testing.T) {
	t.Parallel()
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	c := runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 60*time.Second, t.TempDir(), filepath.Join(t.TempDir(), "metrics.jsonl")
	pass := func() { // a new check's pass 2 on m
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: golang.Go{}, Root: root}
		left, problem := SurvivingAllTests(golang.Go{}, c, root, map[string]string{"calc.go": calc}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none: TestAdd detects the mutant", left, problem)
		}
	}
	pass()
	ran := failedRuns(t, c.Metrics) // the mutant's run fails: TestAdd detects it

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
