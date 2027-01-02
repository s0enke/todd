package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit after which the tree is the last green again is allowed at
// once (#957): it restores what was judged green, whatever the tree on
// disk before it, so no tool runs.
func TestTestEditRestoringTheLastGreenRunsNothing(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": tests}
	root := fixture.Committed(t, files)
	r, _ := base.Next(toy.Toy{}, base.Record{}, files, base.Step{Allowed: true, Green: true, Judged: true})
	if err := base.Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\t[ \"$(missing 2 3)\" = 5 ]\n}\n")
	conf := runner.LoadConfig()
	heard := hear(&conf)

	got := checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", tests)

	if got.Verdict != "allow" || got.Cause != "code-unchanged" {
		t.Errorf("got %s %q (reason %q), want allow code-unchanged", got.Verdict, got.Cause, got.Reason)
	}
	if runs := toolsRan(heard); runs != 0 {
		t.Errorf("%d tool runs, want none", runs)
	}

	// An edit that restores nothing runs tools, and heard has them: so the
	// silence above is of the restoring edit (#1883).
	checkTest(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, conf, root, "calc_test.toy", tests+"test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")
	if toolsRan(heard) == 0 {
		t.Error("no tool run heard of an edit that restores nothing, want some")
	}
}
