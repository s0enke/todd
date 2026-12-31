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

// baseUnlisted is toy whose listing fails in a tree that holds the file
// broken.
type baseUnlisted struct{ toy.Toy }

func (baseUnlisted) DepsCommand() []string {
	argv := toy.Toy{}.DepsCommand()
	argv[2] = "[ -e broken ] && exit 1\n" + argv[2]
	return argv
}

// A checkpoint whose base's listing fails, where the judged tree marks a
// dir, denies todd-error that names the command and the way out (Q104,
// Q135, #1684).
func TestCheckpointWhoseBaseListingFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	seed := "seed() {\n\techo 1\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
		"fixture/fixture.toy": seed,
		"broken":              "",
	})
	if err := os.Remove(filepath.Join(root, "broken")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "fixture", "fixture.toy"), "#toy:testing\n"+seed+"three() {\n\techo 3\n}\n")

	v := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, baseUnlisted{}, runner.LoadConfig(), root, "HEAD")

	if v.Verdict != "deny" || v.Cause != "todd-error" || !strings.Contains(v.Reason, "[ -e broken ]") || !strings.Contains(v.Reason, "git restore") {
		t.Errorf("got %+v, want todd-error with the command and the way out", v)
	}
}
