package check

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// startProbe is toy that notes, each time the check asks it for a tool's
// argv, whether heard already has the check's start.
type startProbe struct {
	toy.Toy
	heard *domaineventtest.Memory
	seen  *[]bool
}

func (p startProbe) asked() {
	*p.seen = append(*p.seen, len(eventsOf[domainevent.CheckStarted](p.heard)) > 0)
}

func (p startProbe) TestCommand(limit time.Duration) []string {
	p.asked()
	return p.Toy.TestCommand(limit)
}

func (p startProbe) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	p.asked()
	return p.Toy.Units(limit, only)
}

func (p startProbe) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	p.asked()
	return p.Toy.UnitsCommand(limit, units)
}

func (p startProbe) NamedTestsCommand(limit time.Duration, tests []string) []string {
	p.asked()
	return p.Toy.NamedTestsCommand(limit, tests)
}

func (p startProbe) Mutation(dir string, funcs []string) ([]string, string) {
	p.asked()
	return p.Toy.Mutation(dir, funcs)
}

func (p startProbe) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	p.asked()
	return p.Toy.TestsMutation(dir, funcs, tests, limit)
}

func (p startProbe) DepsCommand() []string {
	p.asked()
	return p.Toy.DepsCommand()
}

// A check tells its start, with its file and root, before it asks for any
// tool's argv (#891): while the first tool runs, a listener knows which file
// is under check. TestLinesOfACheckShareItsCheckID pins that the line of the
// start joins to the later lines.
func TestCheckEmitsItsStartBeforeAnyRun(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	conf := runner.LoadConfig()
	heard := hear(&conf)
	var seen []bool

	Check(runwire.Broker, runwire.Kept, git.Adapter{}, startProbe{heard: heard, seen: &seen}, conf, root, "calc.toy", "add() {\n\techo $(($2 + $1))\n}\n")

	if len(seen) == 0 || slices.Contains(seen, false) {
		t.Errorf("asked for argv %d times, start heard before each: %v; want it before the first", len(seen), seen)
	}
	want := []domainevent.CheckStarted{{File: "calc.toy", Root: root}}
	if got := eventsOf[domainevent.CheckStarted](heard); !slices.Equal(got, want) {
		t.Errorf("got the starts %+v, want %+v", got, want)
	}
	wantEnded(t, heard)
}
