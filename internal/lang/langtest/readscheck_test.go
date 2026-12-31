package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// readsTeller is toy whose tests read tests and whose mutants read mutants,
// whatever ran; nil: as toy tells.
type readsTeller struct {
	toy.Toy
	tests, mutants *lang.Reads
}

func (k readsTeller) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.Toy.ParseUnits(stdout)
	for i := range m.Units {
		if k.tests != nil {
			m.Units[i].Read = k.tests
		}
	}
	return m, err
}

func (k readsTeller) MutantReads(report []byte) map[string]*lang.Reads {
	out := k.Toy.MutantReads(report)
	for id := range out {
		if k.mutants != nil {
			out[id] = k.mutants
		}
	}
	return out
}

// readsRun is toy whose mutation runs argv.
type readsRun struct {
	toy.Toy
	argv []string
}

func (k readsRun) Mutation(string, []string) ([]string, string) { return k.argv, "" }

// A row's reads fact is, for each package dir it names, the names that the
// mutants of the package read and that its tests do not read without them, in
// the tree after the step, all changes of a bash step and a denied one's too
// (#2197). A name too many or too few fails, and so does a mutant without a
// record, a test that does not tell what it read, or a package without a
// mutant. A failure names the row and the field. An adapter without the fact
// skips it.
func TestCheckReads(t *testing.T) {
	const (
		prod   = "word() {\n\town=p/own.txt\n\tcat \"${own:-q/q.toy}\"\n}\n"
		panics = "test_panics() {\n\t[ -n \"$(word)\" ] || exit 1\n}\n"
		untold = "test_untold() {\n\tcat < p/own.txt\n}\n"
	)
	step := corpus.Change{File: "p/p.toy", Write: prod}
	bash := corpus.Change{File: "p/p_test.toy", Append: "test_other() {\n\tcat q/q.toy\n}\n"}
	bash.More = &step
	all := func(p string) *lang.Reads {
		return &lang.Reads{Files: []string{p + "f"}, Dirs: []string{p + "d"}, Stats: []string{p + "s"}, Programs: []string{p + "p"}}
	}
	for _, tc := range []struct {
		name  string
		l     lang.Language
		step  corpus.Change
		tests string // more tests of p
		reads map[string][]string
		err   string // in the error; "" none
	}{
		{"so", toy.Toy{}, step, "", map[string][]string{"p": {"q/q.toy"}, "q": {}}, ""},
		{"the tests read it too, by a bash step", toy.Toy{}, bash, "", map[string][]string{"p": {}}, ""},
		{"a name too few", toy.Toy{}, step, "", map[string][]string{"p": {}}, `s/step2: reads of "p": [q/q.toy], want []`},
		{"a name too many", toy.Toy{}, step, "", map[string][]string{"p": {"q/q.toy"}, "q": {"p/p.toy"}}, `s/step2: reads of "q": [], want [p/p.toy]`},
		{"names of each kind, in any order", readsTeller{tests: &lang.Reads{}, mutants: all("/")}, step, "", map[string][]string{"p": {"/s", "/p", "/f", "/d"}}, ""},
		{"names of each kind that the tests read", readsTeller{tests: all("/"), mutants: all("/")}, step, "", map[string][]string{"p": {}}, ""},
		{"a mutant that read every file", readsTeller{mutants: &lang.Reads{All: true}}, step, "", map[string][]string{"p": {}}, `s/step2: reads of "p": no record of the mutant p/p.toy:2`},
		{"a mutant without a record", toy.Toy{}, corpus.Change{File: "p/p.toy", Write: "word() {\n\techo hi\n}\n"}, panics, map[string][]string{"p": {}}, `s/step2: reads of "p": no record of the mutant p/p.toy:2`},
		{"a test that does not tell", toy.Toy{}, step, untold, map[string][]string{"p": {}}, `s/step2: reads of "p": test_word does not tell what it read`},
		{"a test that read every file", readsTeller{tests: &lang.Reads{All: true}}, step, "", map[string][]string{"p": {}}, `s/step2: reads of "p": test_word does not tell what it read`},
		{"no mutant", toy.Toy{}, step, "", map[string][]string{"r": {}}, `s/step2: reads of "r": no mutant`},
		{"no such step", toy.Toy{}, corpus.Change{File: "p/p.toy", Old: "no such text", New: "x"}, "", map[string][]string{"p": {}}, "s/step2: reads: the tree: "},
		{"the map fails", mapless{}, step, "", map[string][]string{"p": {}}, "s/step2: reads: the map: no map"},
		{"the mutation run fails", readsRun{argv: []string{"sh", "-c", "exit 3"}}, step, "", map[string][]string{"p": {}}, `s/step2: reads of "p": the mutation run failed: `},
		{"an adapter without the fact", struct{ lang.Language }{toy.Toy{}}, step, "", map[string][]string{"p": {}}, ""},
		{"no field", mapless{}, step, "", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{
				"p/own.txt":    "mild\n",
				"p/p.toy":      "word() {\n\techo hi\n}\n",
				"p/p_test.toy": ". ./p/p.toy\ntest_word() {\n\t[ -n \"$(word)\" ]\n}\n" + tc.tests,
				"q/q.toy":      "limit() {\n\techo 5\n}\n",
				"q/q_test.toy": ". ./q/q.toy\ntest_limit() {\n\t[ \"$(limit)\" = 5 ]\n}\n",
				"r/r.toy":      "# No code.\n",
			}
			r := Row{Name: "s/step2", Want: "green", Files: files, Step: tc.step, Reads: tc.reads}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
