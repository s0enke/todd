package refactor

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// compiling is toy with a pass-one helper. In its check (#2130) each listed
// mutant compiles, so each survives. A run that is no check has an empty
// report.
type compiling struct{ toy.Toy }

func (l compiling) PassOneFor(run lang.PassOneRun) lang.Language {
	if !run.CheckOnly {
		return checkReport{l.Toy, ""}
	}
	return checkReport{l.Toy, strings.ReplaceAll(string(run.Listing), "killed ", "survived ")}
}

func (compiling) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (compiling) PassOneFingerprint() string { return "fp" }

// checkReport is a run of compiling's helper: it writes the report.
type checkReport struct {
	toy.Toy
	report string
}

func (l checkReport) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", `printf %s "$1" > report`, "sh", l.report}, "report"
}

// Two packages of only tests run the code of a package without tests of its
// own (#2130). Pass one runs no test of it, so pass two alone says whether a
// deleted test was the only one that detected a mutant.
func TestOfDeletedTestOfAPackageWithoutTestsOfItsOwn(t *testing.T) {
	const checks = "\t[ \"$(add 2 3)\" = 5 ]\n"
	for name, c := range map[string]struct {
		other          string // the body of the test in the other package
		verdict, cause string
	}{
		"one of two that detect": {checks, "allow", "refactor"},
		"the only one":           {"\tadd 2 3 >/dev/null\n", "deny", "test-weakened"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
			root := fixture.Committed(t, map[string]string{
				"calc.toy":             "add() {\n" + toyAddLine + "\n}\n",
				"e2e/e2e_test.toy":     ". ./calc.toy\ntest_e2e() {\n" + checks + "}\n",
				"smoke/smoke_test.toy": ". ./calc.toy\ntest_smoke() {\n" + c.other + "}\n",
			})

			cfg := headConfig()
			cfg.PassOne = true

			got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, compiling{}, cfg, root, "e2e/e2e_test.toy", ". ./calc.toy\n", judge.State{Result: lang.Green}, nil)

			if got.Verdict != c.verdict || got.Cause != c.cause {
				t.Errorf("got %s %q (%s), want %s %q", got.Verdict, got.Cause, got.Reason, c.verdict, c.cause)
			}
		})
	}
}
