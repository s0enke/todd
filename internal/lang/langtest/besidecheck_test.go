package langtest

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// cannedBeside is toy with a fixed answer about a test-file edit.
type cannedBeside struct {
	toy.Toy
	edit lang.TestFileEdit
	err  error
}

func (c cannedBeside) TestFileEdit(_, _ []byte) (lang.TestFileEdit, error) { return c.edit, c.err }

// A row's beside fact is what the adapter's TestFileEdit reports for the
// step's file, from the tree before the step to the tree after it (#1957):
// nothing, or other for each part it can name. A file that is not there is
// an empty version. A failure names the row and the field; without the
// field, or with an adapter that can't tell, there is no check.
func TestCheckBeside(t *testing.T) {
	added := corpus.Change{File: "calc_test.toy", Append: "test_more() {\n\ttrue\n}\n"}
	command := corpus.Change{File: "calc_test.toy", Append: "echo hi\n"}
	for _, tc := range []struct {
		name   string
		l      lang.Language
		before []corpus.Change
		step   corpus.Change
		beside corpus.Beside
		err    string // in the error; "" none
	}{
		{"a test added", toy.Toy{}, nil, added, "nothing", ""},
		{"a command added", toy.Toy{}, nil, command, "other", ""},
		{"not the changes before the step", toy.Toy{}, []corpus.Change{command}, added, "nothing", ""},
		{"a new file", toy.Toy{}, nil, corpus.Change{File: "new_test.toy", Write: ". ./calc.toy\ntest_a() {\n\ttrue\n}\n"}, "nothing", ""},
		{"a removed file", toy.Toy{}, nil, corpus.Change{File: "calc_test.toy", Remove: true}, "nothing", ""},
		{"a helper changed", cannedBeside{edit: lang.TestFileEdit{Helpers: map[int]bool{1: true}}}, nil, added, "other", ""},
		{"a declaration changed", cannedBeside{edit: lang.TestFileEdit{Decls: []string{"x"}}}, nil, added, "other", ""},
		{"a helper added", cannedBeside{edit: lang.TestFileEdit{Added: []string{"x"}}}, nil, added, "other", ""},
		{"nothing: not so", toy.Toy{}, nil, command, "nothing", "s/step1: beside: other, want nothing"},
		{"other: not so", toy.Toy{}, nil, added, "other", "s/step1: beside: nothing, want other"},
		{"an answer that is an error", cannedBeside{err: errors.New("no parse")}, nil, added, "other", "s/step1: beside: no parse"},
		{"an adapter that can't tell", struct{ lang.Language }{toy.Toy{}}, nil, command, "nothing", ""},
		{"no field", toy.Toy{}, nil, command, "", ""},
		{"a step that can't apply", toy.Toy{}, nil, corpus.Change{File: "calc_test.toy"}, "other", "s/step1: the tree: calc_test.toy: change has no old"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest}, Before: tc.before, Step: tc.step, Beside: tc.beside}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
