package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A row's changed fact is the number of tests of the step's file that the
// diff from the tree before the step to the tree after it names, or all
// (#1582). A file that is not there is an empty version. A failure names
// the row and the field; without the field there is no check.
func TestCheckChanged(t *testing.T) {
	comment := corpus.Change{File: "calc_test.toy", Old: "test_add() {\n", New: "test_add() {\n\t# sum\n"}
	value := corpus.Change{File: "calc_test.toy", Old: "add 2 3", New: "add 3 2"}
	broken := corpus.Change{File: "calc_test.toy", Old: "]\n}\n", New: "]\n"}
	for _, tc := range []struct {
		name    string
		before  []corpus.Change
		step    corpus.Change
		changed corpus.Changed
		err     string // in the error; "" none
	}{
		{"a comment", nil, comment, "0", ""},
		{"a changed test", nil, value, "1", ""},
		{"the step alone, on the changes before it", []corpus.Change{value}, corpus.Change{File: "calc_test.toy", Old: "add 3 2", New: "add 3 2 # sum"}, "1", ""},
		{"not the changes before the step", []corpus.Change{value}, comment, "0", ""},
		{"a new file", nil, corpus.Change{File: "new_test.toy", Write: "test_a() {\n\ttrue\n}\ntest_b() {\n\ttrue\n}\n"}, "2", ""},
		{"a removed file", nil, corpus.Change{File: "calc_test.toy", Remove: true}, "1", ""},
		{"a step that does not parse", nil, broken, "all", ""},
		{"a number: not so", nil, comment, "1", "s/step1: changed: 0, want 1"},
		{"all: not so", nil, value, "all", "s/step1: changed: 1, want all"},
		{"no field", nil, value, "", ""},
		{"a step that can't apply", nil, corpus.Change{File: "calc_test.toy"}, "all", "s/step1: the tree: calc_test.toy: change has no old"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Before: tc.before, Step: tc.step, Changed: tc.changed}

			err := r.Check(toy.Toy{}, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
