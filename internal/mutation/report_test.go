package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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
		{"calc.go": "package calc\n"},
		{"calc.go": "package calc\n", "report": "old\n"},
	} {
		root := fixture.Committed(t, files)

		b, problem := Report(golang.Go{}, writingReport{}, runner.Config{MutationTimeout: 60 * time.Second}, root, ".", nil, nil)

		if problem != "" || string(b) != "new\n" {
			t.Errorf("with %v: report %q, problem %q; want the run's own", files, b, problem)
		}
	}
}

// A mutant no unit detects loses the unit stored as its last detector
// (#230): the next check does not run that unit alone first. TestSub runs
// alone as the hint, then TestSubAgain: neither detects the mutant.
func TestDetectedByForgetsKillerOfSurvivor(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "package calc\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) { _ = Sub(5, 3) }\n\nfunc TestSubAgain(t *testing.T) { _ = Sub(4, 1) }\n",
	})
	sub := lang.Mutant{ID: "sub", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a - b\n+\treturn a + b\n"}
	if err := covcache.SaveKillers(root, map[string][2]string{"sub": {"example.com/calc", "TestSub"}}); err != nil {
		t.Fatal(err)
	}

	left, _, problem := DetectedBy(golang.Go{}, runner.LoadConfig(), root, map[string]string{"calc.go": calc}, []lang.Mutant{sub})

	if killer, ok := covcache.LoadKillers(root)["sub"]; problem != "" || len(left) != 1 || ok {
		t.Errorf("survivors %v, problem %q, stored killer %v; want sub surviving and no killer", left, problem, killer)
	}
}

// A mutant on a later line of a statement moves to the statement's first
// line, where coverage counts it.
func TestAtStatementMovesToStatementStart(t *testing.T) {
	t.Parallel()
	src := "package calc\n\nfunc Add(a, b int) int {\n\treturn add(a,\n\t\tb)\n}\n"

	got := AtStatement(golang.Go{}, []byte(src), lang.Mutant{File: "calc.go", Line: 5})

	if got.Line != 4 {
		t.Errorf("line %d, want 4: the return starts there", got.Line)
	}
}
