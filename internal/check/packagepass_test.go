package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// passing is toy whose units run notes a line in the file ran and reports
// each test it is asked for as passed if pass, else failed, a whole
// package's run as test_other. Its fingerprint lets a check store its runs.
type passing struct {
	toy.Toy
	pass bool
	ran  string
}

func (k passing) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	verdict := "fail"
	if k.pass {
		verdict = "pass"
	}
	argv := []string{"sh", "-c", `echo run >> "$1"; v=$2; shift 2; for t; do echo "$v ${t:-test_other}"; done`, "sh", k.ran, verdict}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (passing) Fingerprint() []string { return []string{"echo", "passing"} }

// A package that fails whole after an edit, a build break, with no result
// before it takes a stored pass of a test of it on the tree before from the
// last green's map (#415): it is broken, and nothing reruns, which here
// would fail.
func TestTransitionTakesAStoredPackagePass(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"other_test.toy": "test_other() {\n\t:\n}\n"})
	ran := filepath.Join(t.TempDir(), "ran")
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	c.Outcomes = &runner.OutcomeCache{Lang: passing{pass: true, ran: ran}, Root: root}
	if err := runwire.Kept.SaveLastGreen(root, covermap.Taken{
		Tree: covermap.Tree{Environment: runner.MapEnvironment(passing{ran: ran}, c, root)},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_other"}}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, problem := runner.UnitsResult(git.Adapter{}, passing{pass: true, ran: ran}, c, root, nil, []lang.Unit{{Package: ".", Test: "test_other"}}); problem != "" {
		t.Fatal(problem)
	}
	c.Outcomes = &runner.OutcomeCache{Lang: passing{ran: ran}, Root: root} // the next check
	before := judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{".", "test_new"}: false}}
	after := judge.State{Result: lang.Amber, Cause: "compile-error", Units: map[lang.UnitID]bool{{".", ""}: false}}

	o := transition(runwire.Kept, git.Adapter{}, passing{ran: ran}, c, root, lang.Production, before, after)

	b, _ := os.ReadFile(ran)
	if runs := strings.Count(string(b), "run"); o.Next != judge.Final || o.Verdict.Cause != "breaks-build" || runs != 1 {
		t.Errorf("got %v after %d runs, want a final breaks-build after the first", o, runs)
	}
}
