package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A test edit that makes an amber tree red is allowed, also when a test it
// changed passes after (#527): the tree before it does not build, so no test
// of it caught a mutant the edit could lose.
func TestTestEditFromAmberToRedAllowed(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	amber := ". ./calc.toy\ntest_add() {\n\tif [ \"$(add 2 3)\" = 5 ]\n}\ntest_red() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n",
	})
	fixture.WriteFile(t, root+"/calc_test.toy", amber)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", strings.Replace(amber, "\tif [", "\t[", 1))

	if got.Verdict != "allow" || got.Cause != "red" {
		t.Errorf("got %+v, want allow red", got)
	}
}

// plainRuns sets an exec prefix that logs each plain test run of a tree
// whose calc_test.toy has marker, and returns the log's path.
func plainRuns(t *testing.T, marker string) string {
	log := filepath.Join(t.TempDir(), "runs.log")
	run := filepath.Join(t.TempDir(), "run.sh")
	fixture.WriteFile(t, run, toy.Toy{}.TestCommand(0)[2])
	prefix := filepath.Join(t.TempDir(), "prefix.sh")
	fixture.WriteFile(t, prefix, "#!/bin/sh\n[ \"$3\" = \"$(cat "+run+")\" ] && grep -q '"+marker+"' calc_test.toy && echo \"$*\" >> "+log+"\nexec \"$@\"\n")
	if err := os.Chmod(prefix, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TODD_EXEC", prefix)
	return log
}

const add = "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

// A test edit that makes a timed-out tree red is denied as before, without
// a plain run of the tree before it (#527): it would only time out again.
func TestTestEditFromTimeoutToRedSkipsRerun(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "2s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	log := plainRuns(t, "sleep")
	root := fixture.Committed(t, map[string]string{
		"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n",
		// sourced before each test: every run hangs until todd's timeout
		"calc_test.toy": ". ./calc.toy\nsleep 60\n" + add,
	})
	// Another test file, not committed: the tree is not clean, so no map of
	// HEAD is saved first (#259), which would hang as well.
	fixture.WriteFile(t, filepath.Join(root, "other_test.toy"), "test_other() {\n\t:\n}\n")

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", ". ./calc.toy\n"+strings.Replace(add, "= 5 ]", "-eq 5 ]", 1)+"test_red() {\n\tfalse\n}\n")

	runs, _ := os.ReadFile(log) // no log: no run
	if got.Verdict != "deny" || got.Cause != "todd-error" || len(runs) > 0 {
		t.Errorf("got %+v, plain runs of the tree before %q; want deny todd-error, none", got, runs)
	}
}
