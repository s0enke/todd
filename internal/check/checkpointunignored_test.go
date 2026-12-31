package check

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// unignoredAt is a port whose at-th list of the ignored files fails. It notes
// the root that this list was asked about.
type unignoredAt struct {
	vcs.VCS
	at    int
	asked *int
	about *string
}

func (u unignoredAt) Ignored(root string) ([]string, error) {
	if *u.asked++; *u.asked == u.at {
		*u.about = root
		return nil, errors.New("fatal: a lock")
	}
	return u.VCS.Ignored(root)
}

// A checkpoint in which git fails once to list the ignored files is a
// todd-error, never an allow, and the same step again gives the right verdict
// (#1570, #2163). The test of the base needs an ignored file to check
// anything: in a copy of the base without that file, the weakened test looks
// as strong as the old one.
func TestCheckpointWithoutTheIgnoredFilesNeverAllows(t *testing.T) {
	for _, staged := range []bool{false, true} {
		t.Run(fmt.Sprintf("staged=%v", staged), func(t *testing.T) {
			_, works := stepWithAnIgnoredFile(t, staged)
			right := works(git.Adapter{})
			if right.Verdict != "deny" || right.Cause == "todd-error" {
				t.Fatalf("with a git that works: got %+v, want a deny of the change", right)
			}
			failed := 0
			for at := 1; ; at++ {
				root, step := stepWithAnIgnoredFile(t, staged)
				asked, about := 0, ""
				got := step(unignoredAt{git.Adapter{}, at, &asked, &about})
				if asked < at {
					break // each question has failed once
				}
				failed++
				wantWithoutAList(t, at, got, right, about == root)
				if again := step(git.Adapter{}); again.Verdict != right.Verdict || again.Cause != right.Cause {
					t.Errorf("question %d failed, the same step again: got %s %q, want %s %q", at, again.Verdict, again.Cause, right.Verdict, right.Cause)
				}
			}
			if failed == 0 {
				t.Error("the checkpoint asked for no list of the ignored files")
			}
		})
	}
}

// stepWithAnIgnoredFile is a checkpoint of a weakened test in a new project,
// at root, with a new cache: of the working tree, or of the staged tree. The
// test of the base checks add only where the ignored gen/enable is.
func stepWithAnIgnoredFile(t *testing.T, staged bool) (root string, step func(vcs.VCS) judge.Verdict) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root = treeOfProject(t, map[string]string{
		".gitignore":    "gen/\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ ! -e gen/enable ] || [ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	fixture.WriteFile(t, filepath.Join(root, "gen", "enable"), "1\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), ". ./calc.toy\ntest_add() {\n\tadd 2 3 >/dev/null\n}\n")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s"})
	if !staged {
		return root, func(v vcs.VCS) judge.Verdict {
			return CheckTree(runwire.Broker, runwire.Kept, v, toy.Toy{}, c, root, "HEAD")
		}
	}
	fixture.Git(t, root, "add", ".")
	tree := fixture.Git(t, root, "write-tree")
	return root, func(v vcs.VCS) judge.Verdict {
		return CheckTreeOf(runwire.Broker, runwire.Kept, v, toy.Toy{}, c, root, "HEAD", tree)
	}
}
