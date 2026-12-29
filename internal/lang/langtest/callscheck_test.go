package langtest

import (
	"errors"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// caller is toy with another command for its calls, and an error of its parse.
type caller struct {
	toy.Toy
	argv []string
	err  error
}

func (c caller) TestCallsCommand([]string) []string { return c.argv }

func (c caller) ParseTestCalls(dirs []string, stdout []byte) (map[string]map[string]map[lang.Function]bool, error) {
	out, err := c.Toy.ParseTestCalls(dirs, stdout)
	return out, errors.Join(err, c.err)
}

// A row's calls fact is, for each package dir it names, the dir's tests and
// the functions that each could call, by file and name, in the tree after the
// step, all changes of a bash step and a denied one's too (#2069). A set that
// differs, or a dir the adapter does not know, fails. A failure names the row
// and the field. An adapter without the fact skips it.
func TestCheckCalls(t *testing.T) {
	step := corpus.Change{File: "calc_test.toy", Append: "test_step() {\n\tfive\n}\n"}
	bash := step
	bash.More = &corpus.Change{File: "more_test.toy", Write: "test_more() {\n\t:\n}\n"}
	want := corpus.Calls{".": {"test_add": {"calc.toy five", "calc.toy add"}, "test_before": {}, "test_step": {"calc.toy five"}}}
	for _, tc := range []struct {
		name  string
		l     lang.Language
		step  corpus.Change
		calls corpus.Calls
		err   string // in the error; "" none
	}{
		{"so", toy.Toy{}, step, want, ""},
		{"a bash step", toy.Toy{}, bash, corpus.Calls{".": {"test_add": {"calc.toy five", "calc.toy add"}, "test_before": {}, "test_more": {}, "test_step": {"calc.toy five"}}}, ""},
		{"a function too few", toy.Toy{}, step, corpus.Calls{".": {"test_add": {"calc.toy add"}, "test_before": {}, "test_step": {"calc.toy five"}}}, `s/step2: calls of ".": map[test_add:[calc.toy add calc.toy five] test_before:[] test_step:[calc.toy five]], want map[test_add:[calc.toy add] test_before:[] test_step:[calc.toy five]]`},
		{"a function of another file", toy.Toy{}, step, corpus.Calls{".": {"test_add": {"calc.toy add", "calc.toy five"}, "test_before": {}, "test_step": {"more.toy five"}}}, `want map[test_add:[calc.toy add calc.toy five] test_before:[] test_step:[more.toy five]]`},
		{"a test too few", toy.Toy{}, step, corpus.Calls{".": {"test_add": {"calc.toy add", "calc.toy five"}}}, `s/step2: calls of ".": `},
		{"the second dir differs", toy.Toy{}, step, corpus.Calls{".": want["."], "geo": {"test_area": {}}}, `s/step2: calls of "geo": map[], want map[test_area:[]]`},
		{"not known", toy.Toy{}, corpus.Change{File: "lost/lost_test.toy", Write: ". ./no.toy\ntest_lost() {\n\t:\n}\n"}, corpus.Calls{"lost": {}}, `s/step2: calls of "lost": unknown, want map[]`},
		{"no such step", toy.Toy{}, corpus.Change{File: "calc.toy", Old: "no such text", New: "x"}, want, "s/step2: calls: the tree: "},
		{"the command fails after output", caller{argv: []string{"sh", "-c", "echo x; exit 1"}}, step, corpus.Calls{".": {}}, "s/step2: calls: the command: exit 1"},
		{"the command can't start", caller{argv: []string{"./no-such-program"}}, step, corpus.Calls{".": {}}, "s/step2: calls: the command: "},
		{"the output does not parse", caller{argv: []string{"true"}, err: errors.New("cut")}, step, corpus.Calls{".": {}}, "s/step2: calls: cut"},
		{"an adapter without the fact", unlisted{toy.Toy{}}, step, corpus.Calls{".": {}}, ""},
		{"no field", caller{argv: []string{"false"}}, step, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{"calc.toy": "add() {\n\tfive\n}\nfive() {\n\techo 5\n}\n", "calc_test.toy": calcTest}
			before := []corpus.Change{{File: "calc_test.toy", Append: "test_before() {\n\t:\n}\n"}}
			r := Row{Name: "s/step2", Want: "green", Files: files, Changes: before, Before: before, Step: tc.step, Calls: tc.calls}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
