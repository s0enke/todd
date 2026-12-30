package langtest

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// binder is toy that knows bindings: its command writes files into the tree and
// runs argv there, and the output is the answer as JSON.
type binder struct {
	toy.Toy
	files map[string][]byte
	argv  []string
}

var errNoAnswer = errors.New("no answer")

func (b binder) BindingsCommand() *lang.Analysis {
	return &lang.Analysis{Files: b.files, Argv: b.argv}
}

func (binder) ParseBindings(stdout []byte) (found lang.Bindings, err error) {
	if len(stdout) == 0 {
		return nil, errNoAnswer
	}
	err = json.Unmarshal(stdout, &found)
	return found, err
}

// A row's binding fact is changed if a declaration of the step's file that has
// bindings before and after the step has other ones after it, and kept if none
// has (#2228), all changes of a bash step and a denied one's too. A failure
// names the row and the field. An adapter without the fact skips it.
func TestCheckBinding(t *testing.T) {
	const do, old, other = `"Do":[{"Name":"x.F","Path":"good"}]`, `"Old":[{"Name":"x.K","Path":"good"}]`, `"Other":[{"Name":"x.F","Path":"mid"}]`
	const inCalc = `{"calc.json":{"Do":[{"Name":"x.F","Path":`
	const inMore = `"more.json":{"Do":[{"Name":"x.F","Path":`
	toBad := corpus.Change{File: "calc.json", Old: inCalc + `"good"`, New: inCalc + `"bad"`}
	toMid := corpus.Change{File: "calc.json", Old: inCalc + `"good"`, New: inCalc + `"mid"`}
	added := corpus.Change{File: "calc.json", Old: old, New: old + "," + other}
	removed := corpus.Change{File: "calc.json", Old: "," + old, New: ""}
	bash := added
	bash.More = &toBad
	replaced := corpus.Change{File: "calc.json", Old: do + "," + old, New: other}
	elsewhere := corpus.Change{File: "calc.json", Old: inMore + `"good"`, New: inMore + `"mid"`}
	asks := binder{files: map[string][]byte{"ask/ask.sh": []byte(`cat "$ASKED"`)}, argv: []string{"sh", "ask/ask.sh"}}
	runs := func(script string) binder { return binder{argv: []string{"sh", "-c", script}} }
	for _, tc := range []struct {
		name    string
		l       lang.Language
		before  []corpus.Change
		step    corpus.Change
		binding corpus.Binding
		err     string // in the error; "" none
	}{
		{"another package", asks, nil, toBad, "changed", ""},
		{"a declaration added", asks, nil, added, "kept", ""},
		{"a declaration removed", asks, nil, removed, "kept", ""},
		{"not the changes before the step", asks, []corpus.Change{toMid}, added, "kept", ""},
		{"another file", asks, nil, elsewhere, "kept", ""},
		{"a bash step", asks, nil, bash, "changed", ""},
		{"kept: not so", asks, nil, toBad, "kept", "s/step2: binding: changed, want kept"},
		{"changed: not so", asks, nil, added, "changed", "s/step2: binding: kept, want changed"},
		{"no declaration in both trees", asks, nil, replaced, "kept", "s/step2: binding: none to compare, want kept"},
		{"no such step", asks, nil, corpus.Change{File: "calc.json", Old: "no such text", New: "x"}, "kept", "s/step2: binding: the tree: "},
		{"the files of the command can't be written", binder{files: map[string][]byte{"calc.json/ask.sh": nil}, argv: []string{"cat", "calc.json"}}, nil, added, "kept", "s/step2: binding: the tree: "},
		{"the command fails after output", runs("cat calc.json; exit 1"), nil, added, "kept", "s/step2: binding: the command: exit 1"},
		{"the command can't start", binder{argv: []string{"./no-such-program"}}, nil, added, "kept", "s/step2: binding: the command: "},
		{"no answer for the tree before", runs(`grep -q Other calc.json && cat calc.json || true`), nil, added, "kept", "s/step2: binding: " + errNoAnswer.Error()},
		{"no answer for the tree after", runs(`grep -q Other calc.json || cat calc.json`), nil, added, "kept", "s/step2: binding: " + errNoAnswer.Error()},
		{"an adapter without the fact", toy.Toy{}, nil, added, "changed", ""},
		{"no field", runs("exit 1"), nil, added, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{"calc.json": `{"calc.json":{` + do + "," + old + `},"more.json":{` + do + `}}`}
			r := Row{Name: "s/step2", Files: files, Before: tc.before, Step: tc.step, Binding: tc.binding}

			err := r.checkBinding(tc.l, t.TempDir(), []string{"ASKED=calc.json"})

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}

// Check checks the binding fact of its row (#2228).
func TestCheckChecksTheBinding(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := Row{
		Name: "s/step1", Want: "green",
		Files:   map[string]string{"calc.toy": calc, "calc_test.toy": calcTest},
		Step:    corpus.Change{File: "notes.toy", Append: "# x\n"},
		Binding: "kept",
	}

	err := r.Check(binder{argv: []string{"echo", "{}"}}, t.TempDir(), nil)

	if want := "s/step1: binding: none to compare, want kept"; err == nil || err.Error() != want {
		t.Errorf("got %v, want %s", err, want)
	}
}
