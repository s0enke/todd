package check

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// A mutant is caught by the tests chosen for it when one of them fails with
// the mutant applied (Q71): the real mutation tool lists the mutants
// without running tests, then only the chosen tests run.
func TestCaughtByChosenTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestWeak(t *testing.T) {\n\t_ = Add(2, 3)\n}\n",
	})
	l, c := golang.Go{}, runner.LoadConfig()

	mutants, problem := mutation.List(l, c, root, nil, ".", []string{"Add"})
	if problem != "" || len(mutants) == 0 {
		t.Fatalf("listMutants: %d mutants, problem %q", len(mutants), problem)
	}
	for _, m := range mutants {
		if m.File != "calc.go" || m.Line != 4 {
			t.Errorf("mutant outside Add: %+v", m)
		}
	}
	// The tree after a test edit: files in place.
	strong := map[string]string{"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestWeak(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"}
	for _, tc := range []struct {
		test  string
		files map[string]string
		want  bool
	}{
		{"TestAdd", nil, true},
		{"TestWeak", nil, false},
		{"TestWeak", strong, true},
	} {
		got, problem := mutation.Caught(l, c, root, tc.files, mutants, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: "example.com/calc", Test: tc.test}}
		})
		if problem != "" {
			t.Fatalf("%s: %s", tc.test, problem)
		}
		if len(got) != len(mutants) || slices.Contains(got, !tc.want) {
			t.Errorf("%s with %d files: caught %v, want all %v", tc.test, len(tc.files), got, tc.want)
		}
	}

	bad := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -99 +99 @@\n-\treturn a + b\n+\treturn a - b\n"} // past the end of calc.go
	if _, problem := mutation.Caught(l, c, root, nil, []lang.Mutant{bad}, func(lang.Mutant) []lang.Unit { return nil }); problem == "" {
		t.Error("a mutant that does not apply: want a problem")
	}
}

// A shadow copy todd can't write is a problem, never a result: here a file
// set below another file.
func TestCaughtShadowCopyFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":  "module example.com/calc\n\ngo 1.24\n",
		"calc.go": "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}

	got, problem := mutation.Caught(golang.Go{}, runner.LoadConfig(), root, map[string]string{"calc.go/x.go": "package x\n"}, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	})

	if problem == "" {
		t.Errorf("caught %v, want a problem", got)
	}
}

// Past the check's deadline no mutant runs (#330). Each run would copy the
// project and start the exec prefix only to be killed at once, which
// counted the mutant caught (a timeout); with hundreds left, the hook's
// timeout came before the deadline deny.
func TestCaughtPastDeadlineRunsNothing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	l, c := golang.Go{}, runner.LoadConfig()
	mutants, problem := mutation.List(l, c, root, nil, ".", []string{"Add"})
	if problem != "" || len(mutants) == 0 {
		t.Fatalf("listMutants: %d mutants, problem %q", len(mutants), problem)
	}
	c.Until = time.Now().Add(-time.Second)

	got, problem := mutation.Caught(l, c, root, nil, mutants, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
	})

	if problem == "" {
		t.Errorf("past the deadline: caught %v, want a problem and no runs", got)
	}
}

// A Q71 mutant run is stored the moment it ends (Q74): the next check takes
// it from the outcome store and does not run the mutant again.
func TestCaughtStoresMutantRuns(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	l, c := golang.Go{}, runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = "60s", t.TempDir(), t.TempDir()+"/metrics.jsonl"
	check := func() { // a new check's Q71 run of m
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		got, problem := mutation.Caught(l, c, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: "example.com/calc", Test: "TestAdd"}}
		})
		if problem != "" || !slices.Equal(got, []bool{true}) {
			t.Fatalf("caught %v, problem %q; want caught by TestAdd", got, problem)
		}
	}
	check()
	ran := failedRuns(t, c.Metrics) // the mutant's run fails: TestAdd detects it

	check()

	if n := failedRuns(t, c.Metrics) - ran; ran == 0 || n != 0 {
		t.Errorf("second check: %d mutant runs (first: %d), want none: the first's run is stored", n, ran)
	}
}
