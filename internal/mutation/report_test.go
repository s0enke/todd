package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// writingReport is a mutation run that writes "new" to its report.
type writingReport struct{ lang.Language }

func (writingReport) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "echo new > report"}, "report"
}

// Report reads the report of its own run: an old one the project holds is
// cleared first, and none to clear is no problem either.
func TestReportClearsOldReport(t *testing.T) {
	t.Parallel()
	for _, files := range []map[string]string{
		{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"},
		{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "report": "old\n"},
	} {
		root := fixture.Committed(t, files)

		b, problem := Report(git.Adapter{}, toy.Toy{}, writingReport{}, runner.Config{MutationTimeout: 60 * time.Second}, root, ".", nil, nil)

		if problem != "" || string(b) != "new\n" {
			t.Errorf("with %v: report %q, problem %q; want the run's own", files, b, problem)
		}
	}
}

// A mutant no unit detects loses the unit stored as its last detector
// (#230): the next check does not run that unit alone first. test_sub runs
// alone as the hint, then test_sub_again: neither detects the mutant.
func TestDetectedByForgetsKillerOfSurvivor(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "sub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_sub() {\n\tsub 5 3\n}\ntest_sub_again() {\n\tsub 4 1\n}\n",
	})
	sub := lang.Mutant{ID: "sub", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 - $2))\n+:\n"}
	if err := cachedir.SaveKillers(root, map[string]lang.UnitID{"sub": {".", "test_sub"}}); err != nil {
		t.Fatal(err)
	}

	left, _, problem := DetectedBy(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, map[string]string{"calc.toy": calc}, []lang.Mutant{sub})

	if killer, ok := cachedir.LoadKillers(root)["sub"]; problem != "" || len(left) != 1 || ok {
		t.Errorf("survivors %v, problem %q, stored killer %v; want sub surviving and no killer", left, problem, killer)
	}
}

// twoLines is toy whose statement on line 5 starts on line 4, as a Go
// statement over two lines does: in toy each line is a statement.
type twoLines struct{ toy.Toy }

func (twoLines) StatementLines([]byte) (map[int]int, error) {
	return map[int]int{4: 4, 5: 4}, nil
}

// A mutant on a later line of a statement moves to the statement's first
// line, where coverage counts it.
func TestAtStatementMovesToStatementStart(t *testing.T) {
	t.Parallel()

	got := AtStatement(twoLines{}, nil, lang.Mutant{File: "calc.toy", Line: 5})

	if got.Line != 4 {
		t.Errorf("line %d, want 4: the statement starts there", got.Line)
	}
}

// filesRun carries a file of its own (not one in the project) and reports its
// content as an escaped mutant's id, so the report shows that content only if
// Report wrote the mutator's files into the shadow beside the project.
type filesRun struct{ fingerprinted }

func (filesRun) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `echo "e $(cat carried.txt)" > report`}, "report"
}

func (filesRun) MutationFiles(string, []string) map[string][]byte {
	return map[string][]byte{"carried.txt": []byte("C1")}
}

// Report writes the mutator's own files — a helper program and its inputs —
// into the shadow before the run (#1090), so a passone-style run finds them.
func TestReportWritesTheMutatorsFiles(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, toolRoot)
	c := runner.Config{MutationTimeout: time.Minute}

	b, problem := Report(git.Adapter{}, fingerprinted{}, filesRun{}, c, root, ".", nil, nil)

	got, _ := escaped(b)
	if problem != "" || len(got) != 1 || got[0].ID != "C1" {
		t.Errorf("report %q (problem %q); want the carried file's content C1", b, problem)
	}
}
