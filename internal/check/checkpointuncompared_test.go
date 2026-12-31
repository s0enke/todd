package check

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// comparesNothing is a git that fails to compare a file with its version at a
// revision.
type comparesNothing struct{ git.Adapter }

func (comparesNothing) Differs(_, _, _ string) (bool, error) {
	return false, errors.New("fatal: a lock")
}

// A changed lock file that git cannot compare is a todd-error: the mounted
// vendor folder may not match it, so neither a run's deny nor a green counts.
// The same step again skips the checkpoint, as for each changed lock file
// (#2163).
func TestCheckpointWithoutTheCompareOfTheLockFile(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := treeOfProject(t, map[string]string{"deps.lock": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "deps.lock"), "2\n")
	c := runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=false"})

	got := CheckTree(runwire.Broker, runwire.Kept, comparesNothing{}, vendoredToy{}, c, root, "HEAD")

	want := "git could not compare deps.lock with its version at the base (fatal: a lock): run the same step again; if it ends here again, fix what git names"
	if got.Verdict != "deny" || got.Cause != "todd-error" || got.Reason != want {
		t.Errorf("got %s %q (%s), want deny todd-error (%s)", got.Verdict, got.Cause, got.Reason, want)
	}
	if again := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, vendoredToy{}, c, root, "HEAD"); again.Verdict != "allow" || again.Cause != "skipped" {
		t.Errorf("the same step again: got %+v, want allow skipped", again)
	}
}

// endsAtTheLock is a port that cannot compare a file, and that must not be
// asked for the changes after that.
type endsAtTheLock struct {
	vcstest.Memory
	t *testing.T
}

func (endsAtTheLock) Differs(_, _, _ string) (bool, error) {
	return false, errors.New("fatal: a lock")
}

func (e endsAtTheLock) Changed(root, _ string) ([]string, error) {
	e.t.Errorf("Changed(%s), want no call", root)
	return nil, nil
}

// No run can change the verdict of a lock file that git could not compare: the
// checkpoint ends there (#2163).
func TestCheckpointWithoutTheCompareEndsThere(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
	root := t.TempDir()
	project, _ := vcstest.State{Tracked: []string{"deps.lock"}}.Memory(t, root)

	got := CheckTree(runwire.Broker, runwire.Kept, endsAtTheLock{project, t}, vendoredToy{}, runner.ConfigFrom([]string{"TODD_EXEC=false"}), root, "HEAD")

	if got.Cause != "todd-error" {
		t.Errorf("got %+v, want a todd-error", got)
	}
}
