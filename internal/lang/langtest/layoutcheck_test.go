package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A row's layout fact holds between the tree before its step and the tree
// after it, a denied one's too (#1648): moved, some function of the step's
// file keeps its Body and changes its Layout; kept, none does. A failure
// names the row and the field; without the field there is no check.
func TestCheckLayout(t *testing.T) {
	inside := corpus.Change{File: "calc.toy", Old: "add() {\n", New: "add() {\n\t# sum\n"}
	above := corpus.Change{File: "calc.toy", Old: "add() {\n", New: "# adds\nadd() {\n"}
	body := corpus.Change{File: "calc.toy", Old: "$1 + $2))\n", New: "$2 + $1))\n\t# swapped\n"}
	for _, tc := range []struct {
		name   string
		step   corpus.Change
		denied bool
		layout corpus.Layout
		err    string // in the error; "" none
	}{
		{"moved: a comment line inside", inside, false, "moved", ""},
		{"moved: a denied step's", inside, true, "moved", ""},
		{"kept: a comment line above", above, false, "kept", ""},
		{"kept: the body changed too", body, false, "kept", ""},
		{"moved: not so", above, false, "moved", "s/step1: layout: kept, want moved"},
		{"kept: not so", inside, false, "kept", "s/step1: layout: moved, want kept"},
		{"no field", inside, false, "", ""},
		{"a step that can't apply", corpus.Change{File: "calc.toy"}, true, "kept", "s/step1: the tree: calc.toy: change has no old"},
		{"a new file", corpus.Change{File: "new.toy", Write: "sub() {\n\techo 0\n}\n"}, false, "kept", "s/step1: the file before:"},
		{"a step that does not parse", corpus.Change{File: "calc.toy", Old: "}\n", New: ""}, true, "kept", "s/step1: the shape after:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Step: tc.step, Layout: tc.layout}
			if !tc.denied {
				r.Changes = []corpus.Change{tc.step}
			}

			err := r.Check(toy.Toy{}, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
