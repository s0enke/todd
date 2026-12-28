package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// cannedNames is toy whose report names the tests of by, whatever ran.
type cannedNames struct {
	toy.Toy
	by map[string]string
}

func (c cannedNames) CaughtBy([]byte) map[string]string { return c.by }

// cannedRun is toy whose mutation runs argv and reports in report.
type cannedRun struct {
	toy.Toy
	argv   []string
	report string
}

func (c cannedRun) Mutation(string, []string) ([]string, string) { return c.argv, c.report }

// noAlone is toy that can't run some tests only against a mutant.
type noAlone struct {
	lang.Language
	lang.CatchNamer
}

// A row's caught fact is about the mutants of the step's package in the tree
// after the step, against all its tests (#2133): named, the report names a
// test for each caught one, and that test alone catches it too; unnamed, it
// names none. The first test that failed is the name, also with a panic
// after it; a panic before it gives none. A failure names the row and the
// field; without the field, or with an adapter that names no test, there is
// no check.
func TestCheckCaught(t *testing.T) {
	const (
		fails  = "test_fails() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
		panics = "test_panics() {\n\t[ \"$(add 2 3)\" = 5 ] || exit 1\n}\n"
		passes = "test_passes() {\n\t:\n}\n"
		source = ". ./calc.toy\n"
	)
	for _, tc := range []struct {
		name   string
		l      lang.Language
		tests  string // the test file after the step
		caught corpus.Caught
		err    string // in the error; "" none
	}{
		{"a test fails", toy.Toy{}, passes + fails, "named", ""},
		{"a test fails, a later one panics", toy.Toy{}, fails + panics, "named", ""},
		{"a test panics, a later one fails", toy.Toy{}, panics + fails, "unnamed", ""},
		{"named: not so", toy.Toy{}, panics + fails, "named", "s/step1: caught: calc.toy:2 by no named test, want named"},
		{"unnamed: not so", toy.Toy{}, fails, "unnamed", "s/step1: caught: calc.toy:2 by test_fails, want unnamed"},
		{"no mutant caught, named", toy.Toy{}, passes, "named", "s/step1: caught: no mutant"},
		{"no mutant caught, unnamed", toy.Toy{}, passes, "unnamed", "s/step1: caught: no mutant"},
		{"a name that does not catch it", cannedNames{by: map[string]string{"calc.toy:2": "test_passes"}}, passes + fails, "named", "s/step1: caught: calc.toy:2 by test_passes, which alone does not catch it"},
		{"a run that fails", cannedRun{argv: []string{"sh", "-c", "exit 3"}}, fails, "named", "s/step1: caught: the mutation run failed: "},
		{"a report that is not there", cannedRun{argv: []string{"true"}, report: "none.txt"}, fails, "named", "s/step1: caught: the report: open "},
		{"an adapter that can't run a test alone", noAlone{toy.Toy{}, toy.Toy{}}, fails, "named", "s/step1: caught: the adapter can't run one test against a mutant"},
		{"an adapter that names no test", struct{ lang.Language }{toy.Toy{}}, fails, "unnamed", ""},
		{"no field", toy.Toy{}, passes, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			step := corpus.Change{File: "calc_test.toy", Write: source + tc.tests}
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Changes: []corpus.Change{step}, Step: step, Caught: tc.caught}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}

// The tree of the caught check is the one after the step, with the changes
// before it: a step that can't apply is an error that names the row.
func TestCheckCaughtTree(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	files := map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\n"}
	before := corpus.Change{File: "calc_test.toy", Append: "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"}
	after := corpus.Change{File: "calc_test.toy", Append: "test_more() {\n\t:\n}\n"}
	r := Row{Name: "s/step2", Want: "green", Files: files, Changes: []corpus.Change{before, after}, Before: []corpus.Change{before}, Step: after, Caught: "named"}
	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}

	r.Changes, r.Step = r.Before, corpus.Change{File: "calc_test.toy"}
	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "s/step2: caught: the tree: calc_test.toy: change has no old") {
		t.Errorf("got %v, want an error about the tree", err)
	}
}
