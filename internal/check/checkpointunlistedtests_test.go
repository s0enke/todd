package check

import (
	"errors"
	"runtime"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// failsWithin is a port whose first list of the changes in root that the
// function named within asks for fails.
type failsWithin struct {
	vcs.VCS
	root, within string
	failed       *bool
}

func (f failsWithin) Changed(root, rev string) ([]string, error) {
	if root == f.root && !*f.failed && calledFrom(f.within) {
		*f.failed = true
		return nil, errors.New("fatal: a lock")
	}
	return f.VCS.Changed(root, rev)
}

func calledFrom(function string) bool {
	pcs := make([]uintptr, 128)
	frames := runtime.CallersFrames(pcs[:runtime.Callers(1, pcs)])
	for {
		frame, more := frames.Next()
		if frame.Function == function {
			return true
		}
		if !more {
			return false
		}
	}
}

// A changed production file and a weakened test: the gate allows the file, and
// then git fails to list the changed tests. That is no "no test changed": the
// last green stays, so the same step again still denies the weakened test. The
// sweep of all lists has no such project, as it takes 40 s for one (#2161).
func TestCheckpointWithoutTheListOfTheChangedTestsMovesNoLastGreen(t *testing.T) {
	root, step := stepOf(t, map[string]string{
		"calc.toy":      "# note\nadd() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n",
	}, false)
	failed := false

	got := step(failsWithin{git.Adapter{}, root, "github.com/s0enke/todd/internal/refactor.ChangedTestsSince", &failed})

	if !failed {
		t.Fatal("no list was asked for within refactor.ChangedTestsSince")
	}
	right := step(git.Adapter{})
	if right.Verdict != "deny" || right.Cause != "test-weakened" {
		t.Errorf("the same step again: got %s %q, want deny test-weakened", right.Verdict, right.Cause)
	}
	wantWithoutAList(t, 1, got, right, true)
}
