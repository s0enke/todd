package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A tree that differs from its base keeps the files git ignores too (#280):
// the commit refactors add, and a test reads an ignored file.
func TestCheckTreeOfChangedTreeKeepsIgnoredFiles(t *testing.T) {
	test := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ] && [ \"$(cat limit.txt)\" = 5 ]\n}\n"
	root := treeOfProject(t, map[string]string{"calc_test.toy": test, ".gitignore": "limit.txt\n"})
	fixture.WriteFile(t, filepath.Join(root, "limit.txt"), "5")
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")
	if out, err := exec.Command("git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "refactor").CombinedOutput(); err != nil {
		t.Fatalf("git commit: %v\n%s", err, out)
	}

	got := CheckTreeOf(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"}), root, "HEAD^", "HEAD")

	if got.Verdict != "allow" || got.Cause != "refactor" {
		t.Errorf("got %s %q (%s), want allow refactor", got.Verdict, got.Cause, got.Reason)
	}
}

// copyVendorToy is toy with a vendor folder.
type copyVendorToy struct{ toy.Toy }

func (copyVendorToy) Vendor() (dir, lock string) { return "vendor", "deps.lock" }

// The ignored files are copied, all but the vendor folder.
func TestCopyIgnoredSkipsTheVendorFolder(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Ignored: []string{"vendor/x", "gen/y"}, IgnoredDirs: []string{"vendor/", "gen/"}}.Memory(t, root)
	fixture.WriteFile(t, filepath.Join(root, "vendor", "x"), "x")
	fixture.WriteFile(t, filepath.Join(root, "gen", "y"), "y")
	dst := t.TempDir()

	copyIgnored(port, copyVendorToy{}, root, dst)

	if _, err := os.Stat(filepath.Join(dst, "gen", "y")); err != nil {
		t.Errorf("gen/y not copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "vendor", "x")); err == nil {
		t.Error("vendor/x copied")
	}
}

// A production edit on a green tree that breaks a passing test is denied
// from the state the edit leaves.
func TestProdEditStepsOnGreenTreeJudgesTheEditsState(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	before, problem := result.State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, nil, false)
	if problem != "" || before.Result != lang.Green {
		t.Fatalf("before: %+v %q, want green", before, problem)
	}

	got := prodEditSteps(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc.toy", "add() {\n\techo $(($1 - $2))\n}\n", before, judge.State{})

	if got.Verdict != "deny" || got.Cause != "refactor-breaks-tests" {
		t.Errorf("got %s %q (%s), want deny refactor-breaks-tests", got.Verdict, got.Cause, got.Reason)
	}
}
