package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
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
	heard := hear(&c)
	mutants := []lang.Mutant{
		{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n", ID: "m2"},
		{File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n", ID: "m5"},
	}

	if _, problem := SurvivingAllTests(runwire.Broker, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": calc}, mutants); problem != "" {
		t.Fatal(problem)
	}

	got := map[int]bool{}  // line -> survived
	by := map[int]string{} // line -> its ID, the package and test that detected it
	for _, e := range eventsOf[domainevent.MutantNeededPassTwo](heard) {
		if e.File != "calc.toy" || e.Mutator != "statement/remove" || e.Units != 1 || e.Took.Milliseconds() <= 0 {
			t.Errorf("event %+v, want calc.toy, statement/remove, 1 unit and a time of 1 ms or more (a run takes time)", e)
		}
		got[e.Line] = e.Survived
		by[e.Line] = e.ID + " " + e.Package + " " + e.Test
	}
	if len(got) != 2 || got[2] || !got[5] {
		t.Errorf("pass 2 mutant events (line -> survived) %v, want 2 detected and 5 survived", got)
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
	c.TestTimeout, c.Cache = 60*time.Second, t.TempDir()
	heard := hear(&c)
	pass := func() { // a new check's pass 2 on m
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: failing{}, Root: root}
		left, problem := SurvivingAllTests(runwire.Broker, git.Adapter{}, failing{}, c, root, map[string]string{"calc.toy": calc}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none: test_add detects the mutant", left, problem)
		}
	}
	pass()
	ran := runsFailed(heard) // the mutant's run fails: test_add detects it

	pass()

	if n := runsFailed(heard) - ran; ran == 0 || n != 0 {
		t.Errorf("second check: %d mutant runs (first: %d), want none: the first's run is stored", n, ran)
	}
	if storedRuns(heard) == 0 {
		t.Error("no stored run logged, want the second check's")
	}
}
