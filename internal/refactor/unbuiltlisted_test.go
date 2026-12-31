package refactor

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// unbuiltBranch is line 3 of calc.toy, which no mutant can remove: the file
// does not parse without it.
const unbuiltBranch = "\t\tif [ \"$1\" -lt -9 ]; then"

// unbuiltListed is toy with a pass-one helper. Its list of mutants also has
// one that does not build, as the list for Go has. The check of the helper
// takes that mutant out and leaves the others.
type unbuiltListed struct{ toy.Toy }

func (l unbuiltListed) MutantList(dir string, funcs []string) ([]string, string) {
	argv, report := l.Toy.MutantList(dir, funcs)
	add := `"${@:3}" && printf 'killed calc.toy 3 %s\n' "$1" >> "$2"`
	return append([]string{"bash", "-c", add, "bash", unbuiltBranch, report}, argv...), report
}

func (l unbuiltListed) PassOneFor(run lang.PassOneRun) lang.Language {
	return unbuiltChecked{l.Toy, string(run.Listing)}
}

func (unbuiltListed) PassOneStats([]byte) lang.PassOneStats { return lang.PassOneStats{} }

func (unbuiltListed) PassOneFingerprint() string { return "fp" }

// unbuiltChecked is the helper's run of unbuiltListed: each mutant of the
// listing survives, except the one that does not build.
type unbuiltChecked struct {
	toy.Toy
	listing string
}

func (l unbuiltChecked) Mutation(string, []string) ([]string, string) {
	const report = "report"
	keep := `printf '%s' "$1" | sed -e '/^killed calc.toy 3 /d' -e 's/^killed/survived/' > "$2"`
	return []string{"bash", "-c", keep, "bash", l.listing, report}, report
}

// An edit takes the only call that runs a line out of a test that asserted
// nothing there (#2130). The mutant of that line does not build, so no test
// detected it before the edit, also where the package has no tests of its own.
func TestOfRemovedCallOfALineWhoseMutantDoesNotBuild(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // macOS: ~/Library/Caches
	root := fixture.Committed(t, map[string]string{
		"calc.toy":         "sign() {\n\tif [ \"$1\" -lt 0 ]; then\n" + unbuiltBranch + "\n\t\t\techo big\n\t\tfi\n\tfi\n}\n",
		"e2e/e2e_test.toy": ". ./calc.toy\ntest_e2e() {\n\tsign 5\n\tsign -5\n}\n",
	})
	c := headConfig()
	c.PassOne = true

	got := OfGated(runwire.Broker, runwire.Kept, git.Adapter{}, unbuiltListed{}, c, root, "e2e/e2e_test.toy", ". ./calc.toy\ntest_e2e() {\n\tsign 5\n}\n", judge.State{Result: lang.Green}, nil)

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}
