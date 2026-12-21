package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// A mutant is caught by the tests chosen for it when one of them fails with
// the mutant applied (Q71): the real mutation tool lists the mutants
// without running tests, then only the chosen tests run.
func TestCaughtByChosenTests(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_weak() {\n\tadd 2 3\n}\n",
	})
	l, c := toy.Toy{}, runner.LoadConfig()

	mutants, problem := List(toddignore.VCS, l, c, root, nil, ".", []string{"add"})
	if problem != "" || len(mutants) == 0 {
		t.Fatalf("listMutants: %d mutants, problem %q", len(mutants), problem)
	}
	for _, m := range mutants {
		if m.File != "calc.toy" || m.Line != 2 {
			t.Errorf("mutant outside add: %+v", m)
		}
	}
	// The tree after a test edit: files in place.
	strong := map[string]string{"calc_test.toy": ". ./calc.toy\ntest_weak() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"}
	for _, tc := range []struct {
		test  string
		files map[string]string
		want  bool
	}{
		{"test_add", nil, true},
		{"test_weak", nil, false},
		{"test_weak", strong, true},
	} {
		got, problem := Caught(toddignore.VCS, l, c, nil, root, tc.files, mutants, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: ".", Test: tc.test}}
		})
		if problem != "" {
			t.Fatalf("%s: %s", tc.test, problem)
		}
		if len(got) != len(mutants) || slices.Contains(got, !tc.want) {
			t.Errorf("%s with %d files: caught %v, want all %v", tc.test, len(tc.files), got, tc.want)
		}
	}

	bad := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -99 +99 @@\n-\techo $(($1 + $2))\n+:\n"} // past the end of calc.toy
	if _, problem := Caught(toddignore.VCS, l, c, nil, root, nil, []lang.Mutant{bad}, func(lang.Mutant) []lang.Unit { return nil }); problem == "" {
		t.Error("a mutant that does not apply: want a problem")
	}
}

// A shadow copy todd can't write is a problem, never a result: here a file
// set below another file.
func TestCaughtShadowCopyFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n",
	})
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}

	got, problem := Caught(toddignore.VCS, toy.Toy{}, runner.LoadConfig(), nil, root, map[string]string{"calc.toy/x.toy": "x() {\n\t:\n}\n"}, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}}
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
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l, c := toy.Toy{}, runner.LoadConfig()
	mutants, problem := List(toddignore.VCS, l, c, root, nil, ".", []string{"add"})
	if problem != "" || len(mutants) == 0 {
		t.Fatalf("listMutants: %d mutants, problem %q", len(mutants), problem)
	}
	c.Until = time.Now().Add(-time.Second)

	got, problem := Caught(toddignore.VCS, l, c, nil, root, nil, mutants, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}}
	})

	if problem == "" {
		t.Errorf("past the deadline: caught %v, want a problem and no runs", got)
	}
}

// failing is toy with a fingerprint whose units runs exit 1 when a test
// fails, as go test's do: the metrics count them as failed tool runs.
type failing struct{ fingerprinted }

func (f failing) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return append([]string{"bash", "-c", `out=$("$@"); echo "$out"; case "$out" in *"fail "*) exit 1 ;; esac`, "bash"}, f.Toy.UnitsCommand(limit, units)...)
}

// A Q71 mutant run is stored the moment it ends (Q74): the next check takes
// it from the outcome store and does not run the mutant again.
func TestCaughtStoresMutantRuns(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	l, c := failing{}, runner.LoadConfig()
	c.TestTimeout, c.Cache, c.Metrics = 60*time.Second, t.TempDir(), t.TempDir()+"/metrics.jsonl"
	check := func() { // a new check's Q71 run of m
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		got, problem := Caught(toddignore.VCS, l, c, nil, root, nil, []lang.Mutant{m}, func(lang.Mutant) []lang.Unit {
			return []lang.Unit{{Package: ".", Test: "test_add"}}
		})
		if problem != "" || !slices.Equal(got, []bool{true}) {
			t.Fatalf("caught %v, problem %q; want caught by test_add", got, problem)
		}
	}
	check()
	ran := failedRuns(t, c.Metrics) // the mutant's run fails: test_add detects it

	check()

	if n := failedRuns(t, c.Metrics) - ran; ran == 0 || n != 0 {
		t.Errorf("second check: %d mutant runs (first: %d), want none: the first's run is stored", n, ran)
	}
}
