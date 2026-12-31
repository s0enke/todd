package added

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// unbuiltLine is a line of calc/calc.toy that no mutant can remove: the file
// does not parse without it.
const unbuiltLine = "\tif [ \"$1\" -lt 0 ]; then"

// unbuiltListed is toy with a pass-one helper. Its list of mutants has only
// one that does not build, as the list for Go can have. The check of the
// helper takes that mutant out.
type unbuiltListed struct{ toy.Toy }

func (l unbuiltListed) MutantList(dir string, funcs []string) ([]string, string) {
	_, report := l.Toy.MutantList(dir, funcs)
	return []string{"bash", "-c", `printf 'killed calc/calc.toy 2 %s\n' "$1" > "$2"`, "bash", unbuiltLine, report}, report
}

func (l unbuiltListed) PassOneFor(lang.PassOneRun) lang.Language { return unbuiltChecked(l) }

func (unbuiltListed) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (unbuiltListed) PassOneFingerprint() string { return "fp" }

// unbuiltChecked is the helper's run of unbuiltListed: no mutant survives.
type unbuiltChecked struct{ toy.Toy }

func (unbuiltChecked) Mutation(string, []string) ([]string, string) {
	return []string{"bash", "-c", ": > report"}, "report"
}

// An added test that asserts nothing has no kill, also where the package
// that it runs has no tests of its own (#2130): a mutant that does not build
// is no mutant, and no test detects it.
func TestOfCountsNoMutantThatDoesNotBuild(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	old := ". ./calc/calc.toy\ntest_e2e() {\n\t:\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":    "sign() {\n" + unbuiltLine + "\n\t\techo -1\n\tfi\n}\n",
		"e2e/e2e_test.toy": old,
	})
	c := runner.LoadConfig()
	c.PassOne = true

	kills, problem := Of(runwire.Broker, git.Adapter{}, unbuiltListed{}, c, root, "e2e/e2e_test.toy", old+"test_sign() {\n\tsign -5\n}\n")

	if problem != "" || len(kills) != 0 {
		t.Errorf("kills %v, problem %q; want none", kills, problem)
	}
}
