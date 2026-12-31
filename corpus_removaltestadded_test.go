package todd_test

import (
	"testing"

	"github.com/s0enke/todd/internal/check"
	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A deletion that breaks only tests that ran it is a removal (Q111) also
// when a test file differs from the base and the tree is green (#1890): with
// T0 only, a judged test add leaves it so, as it writes no first record
// (#558); with a record, a test add no check judged does. The scenarios are
// inline, as runScenario records each green base and takes no outside step.
// That is a gap to ADR 0003 (verdicts live in the catalogue), open until
// #1922 teaches runScenario the outside step; a run with T0 only has no
// ticket yet.
func TestCorpusRemovalAfterTestAdd(t *testing.T) {
	t.Parallel()
	fx := corpus.Fixture{
		Base: "ledger",
		Files: map[string]string{
			"fee.toy":      "fee() {\n\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n\tif [ \"$1\" -lt 10 ]; then\n\t\techo 1\n\t\treturn\n\tfi\n\tbase $1\n}\nbase() {\n\techo $(($1 / 10))\n}\n",
			"fee_test.toy": ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\ntest_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\ntest_fee_min() {\n\t[ \"$(fee 5)\" = 1 ]\n}\n",
		},
		Steps: []corpus.Change{
			{File: "fee_test.toy", Append: "test_fee_mid() {\n\t[ \"$(fee 20)\" = 2 ]\n}\n"},
			{File: "fee.toy", Old: "\tif [ \"$1\" -gt 100 ]; then\n\t\techo 0\n\t\treturn\n\tfi\n", New: ""},
		},
	}
	removal := corpus.Step{Kind: "edit", Does: "delete the high guard", Expect: "allow", Cause: "removal", After: "red"}

	t.Run("a record, the test add not judged", func(t *testing.T) {
		t.Parallel()
		runOutsideScenario(t, corpus.Scenario{Steps: []corpus.Step{
			{Kind: "outside", Does: "a Bash write adds a test that passes"},
			removal,
		}}, fx)
	})
	t.Run("T0 only", func(t *testing.T) {
		t.Parallel()
		files, err := corpus.Files(corpusDir, "toy", fx)
		if err != nil {
			t.Fatal(err)
		}
		dir := gitRepo(t, files)
		for i, step := range []corpus.Step{
			{Does: "add a test that passes", Expect: "allow", Cause: "test-redundant", After: "green"},
			removal,
		} {
			ch := fx.Steps[i]
			got := check.Check(runwire.Broker, runwire.Kept, gitAdapter, toy.Toy{}, runner.LoadConfig(), dir, ch.File, applyChange(t, dir, ch))
			if got.Verdict != step.Expect || got.Cause != step.Cause || got.After != step.After {
				t.Errorf("step %d (%s): got %s %q after %q, want %s %q after %q (reason %q)",
					i+1, step.Does, got.Verdict, got.Cause, got.After, step.Expect, step.Cause, step.After, got.Reason)
			}
			land(t, dir, ch)
		}
	})
}
