package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A stub written outside todd is judged at the next edit, and red still
// comes before green (#1425): amber/missing-function with the stub as an
// outside step. The scenario is inline, as runScenario takes no outside
// step yet and TestCorpus gives it every toy fixture. That is a gap to ADR
// 0003 (verdicts live in the catalogue), open until #1922 teaches
// runScenario the step and moves the scenario there.
func TestCorpusOutsideStep(t *testing.T) {
	t.Parallel()
	runOutsideScenario(t, corpus.Scenario{Steps: []corpus.Step{
		{Kind: "edit", Does: "test calls a missing function", Expect: "allow", Cause: "amber", After: "amber/compile-error"},
		{Kind: "outside", Does: "a Bash write adds a stub that returns a literal"},
		{Kind: "edit", Does: "real implementation", Expect: "allow", Cause: "red", After: "green"},
	}}, corpus.Fixture{Base: "calc", Steps: []corpus.Change{
		{File: "calc_test.toy", Append: "test_sub() {\n\t[ \"$(sub 3 2)\" = 1 ] || { echo \"want 1\"; return 1; }\n}\n"},
		{File: "calc.toy", Append: "sub() {\n\techo 0\n}\n"},
		{File: "calc.toy", Old: "\techo 0\n", New: "\techo $(($1 - $2))\n"},
	}})
}

// runOutsideScenario runs sc on toy: an edit step, always an allow here, is
// judged by the check, and an outside step lands with no check. It takes no
// other kind, no pending and no says.
func runOutsideScenario(t *testing.T, sc corpus.Scenario, fx corpus.Fixture) {
	t.Helper()
	files, err := corpus.Files(corpusDir, "toy", fx)
	if err != nil {
		t.Fatal(err)
	}
	dir := gitRepo(t, files)
	recordGreenBase(t, toy.Toy{}, "toy", dir, fx)

	for i, step := range sc.Steps {
		ch := fx.Steps[i]
		if step.Kind != "outside" {
			got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, applyChange(t, dir, ch))
			if got.Verdict != step.Expect || got.Cause != step.Cause || got.After != step.After {
				t.Errorf("step %d (%s): got %s %q after %q, want %s %q after %q (reason %q)",
					i+1, step.Does, got.Verdict, got.Cause, got.After, step.Expect, step.Cause, step.After, got.Reason)
			}
		}
		if step.Lands() {
			land(t, dir, ch)
		}
	}
}
