package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs"
)

// lostFiles is a git that knows each commit, and that has lost it when it is
// asked for a file.
type lostFiles struct{ git.Adapter }

func (lostFiles) File(_, _, _ string) ([]byte, error) { return nil, vcs.ErrNoCommit }

// The staged tree's base has another name than HEAD. When git loses it before
// it reads the lock file there, the checkpoint is a todd-error: a lock file
// that git could not compare is no changed one, which skips the checkpoint
// (#2162).
func TestCheckTreeOfNotesALostBase(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := treeOfProject(t, map[string]string{"deps.lock": "1\n"})
	base := fixture.Git(t, root, "rev-parse", "HEAD")
	fixture.WriteFile(t, filepath.Join(root, "deps.lock"), "2\n")
	fixture.Git(t, root, "add", ".")
	tree := fixture.Git(t, root, "write-tree")

	got := CheckTreeOf(runwire.Broker, runwire.Kept, lostFiles{}, vendoredToy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=false"}), root, base, tree)

	want := "git could not read deps.lock at the base (" + vcs.ErrNoCommit.Error() + "): run the same step again; if it ends here again, fix what git names"
	if got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %s %q (%s), want deny todd-error (%s)", got.Verdict, got.Cause, got.Reason, want)
	}
}
