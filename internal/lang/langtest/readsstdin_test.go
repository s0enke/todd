package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
)

// asked is helped whose helper gets its input on stdin (#1813).
type asked struct{ helped }

func (a asked) PassOneFor(run lang.PassOneRun) lang.Language {
	return askedRun{helperRun{a.helped, run}}
}

// askedRun is the run of that helper: its report is its stdin.
type askedRun struct{ helperRun }

func (askedRun) Mutation(string, []string) ([]string, string) { return []string{"cat"}, "" }

func (askedRun) MutationFiles(string, []string) map[string][]byte { return nil }

func (r askedRun) MutationStdin(pkg string, _ []string) []byte {
	return r.helperRun.MutationFiles(pkg, nil)["helper/"+pkg]
}

// The check of the reads gives a helper the stdin that todd gives it (#1813).
func TestCheckReadsOfAHelperWithStdin(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	files := map[string]string{
		"p/own.txt":    "mild\n",
		"p/p.toy":      "word() {\n\techo hi\n}\n",
		"p/p_test.toy": ". ./p/p.toy\ntest_word() {\n\t[ -n \"$(word)\" ]\n}\n",
		"q/q.toy":      "limit() {\n\techo 5\n}\n",
	}
	step := corpus.Change{File: "p/p.toy", Write: "word() {\n\town=p/own.txt\n\tcat \"${own:-q/q.toy}\"\n}\n"}
	r := Row{Name: "s/step1", Want: "green", Files: files, Step: step, Reads: map[string][]string{"p": {"q/q.toy"}}}

	if err := r.Check(asked{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
