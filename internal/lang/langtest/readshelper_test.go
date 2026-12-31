package langtest

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// helped is toy whose pass-one helper tells what the mutants read, as Go's
// does. Its own mutation run fails.
type helped struct {
	toy.Toy
	list         []string // runs in place of the listing; nil: toy's
	removed      string   // the mutant that the type check removes
	untold       string   // the mutant without a record
	badSurvivors error    // of the survivors in a report
}

func (h helped) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "exit 3"}, ""
}

func (h helped) MutantList(pkg string, funcs []string) ([]string, string) {
	if h.list != nil {
		return h.list, ""
	}
	return h.Toy.MutantList(pkg, funcs)
}

func (h helped) ParseSurvivors(report []byte) ([]lang.Mutant, error) {
	survivors, err := h.Toy.ParseSurvivors(report)
	return survivors, errors.Join(err, h.badSurvivors)
}

func (h helped) PassOneFor(run lang.PassOneRun) lang.Language { return helperRun{h, run} }

func (h helped) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TypeCheckRemovedMutants: []lang.PassOneRemoved{{ID: h.removed}}}
}

func (helped) PassOneFingerprint() string { return "helped" }

// helperRun is the helper's run. Its report comes with its files: each mutant
// of the listing is killed. One whose file prints q/q.toy without the line
// before has read it. A run without limits tells nothing.
type helperRun struct {
	helped
	run lang.PassOneRun
}

func (helperRun) Mutation(pkg string, _ []string) ([]string, string) {
	return []string{"true"}, "helper/" + pkg
}

func (r helperRun) MutationFiles(pkg string, _ []string) map[string][]byte {
	report := string(r.run.Listing)
	mutants, _ := r.ParseMutation(r.run.Listing)
	for _, m := range mutants {
		if m.ID == r.removed || m.ID == r.untold || r.run.Limit <= 0 || r.run.CPULimit <= 0 {
			continue
		}
		report += fmt.Sprintf("reads %s %d\n", m.File, m.Line)
		if strings.Contains(r.run.Mutated[m.ID], "{\n:\n\tcat \"${own:-q/q.toy}\"\n") {
			report += fmt.Sprintf("read %s %d q/q.toy\n", m.File, m.Line)
		}
	}
	return map[string][]byte{"helper/" + pkg: []byte(report)}
}

// The reads of an adapter with a pass-one helper are those of the helper's
// report (#2197): it runs each mutant of the listing, in its mutated file and
// with limits. A mutant that the type check removed ran no test, so it needs
// no record.
func TestCheckReadsOfAHelper(t *testing.T) {
	for _, tc := range []struct {
		name  string
		l     helped
		reads []string
		err   string // in the error; "" none
	}{
		{"so", helped{}, []string{"q/q.toy"}, ""},
		{"not so", helped{}, []string{}, `s/step1: reads of "p": [q/q.toy], want []`},
		{"a removed mutant", helped{removed: "p/p.toy:3"}, []string{"q/q.toy"}, ""},
		{"a mutant without a record", helped{untold: "p/p.toy:3"}, []string{"q/q.toy"}, `s/step1: reads of "p": no record of the mutant p/p.toy:3`},
		{"the listing fails", helped{list: []string{"sh", "-c", "exit 3"}}, []string{"q/q.toy"}, `s/step1: reads of "p": the mutation run failed: `},
		{"the report does not parse", helped{badSurvivors: errors.New("bad report")}, []string{"q/q.toy"}, `s/step1: reads of "p": bad report`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			files := map[string]string{
				"p/own.txt":    "mild\n",
				"p/p.toy":      "word() {\n\techo hi\n}\n",
				"p/p_test.toy": ". ./p/p.toy\ntest_word() {\n\t[ -n \"$(word)\" ]\n}\n",
				"q/q.toy":      "limit() {\n\techo 5\n}\n",
			}
			step := corpus.Change{File: "p/p.toy", Write: "word() {\n\town=p/own.txt\n\tcat \"${own:-q/q.toy}\"\n}\n"}
			r := Row{Name: "s/step1", Want: "green", Files: files, Step: step, Reads: map[string][]string{"p": tc.reads}}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}
