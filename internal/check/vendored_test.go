package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// vendoredToy is toy with a vendor folder and the lock file that pins it,
// as the PHP adapter has Composer's vendor/ and composer.lock.
type vendoredToy struct{ toy.Toy }

func (vendoredToy) Vendor() (dir, lock string) { return "vendor", "deps.lock" }

// A checkpoint of a vendored adapter (PHP's) on a tree whose lock file
// differs from the base is skipped, before any tool runs: the mounted
// vendor/ may not match it (#287, #383).
func TestPHPCheckpointSkipsChangedLock(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Tracked: []string{"deps.lock"}, Disk: map[string]string{"deps.lock": "{\"packages\": []}\n"}}.Memory(t, root)

	got := CheckTree(runwire.Broker, runwire.Kept, port, vendoredToy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", "TODD_EXEC=false"}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "skipped" || !strings.Contains(got.Reason, "deps.lock") {
		t.Errorf("got %s %q (%s), want allow skipped naming deps.lock", got.Verdict, got.Cause, got.Reason)
	}
}

// A checkpoint of a vendored adapter (PHP's) runs its tests without
// vendor/ in the shadow copy: the exec prefix mounts it (#287). This prefix
// reports green only when vendor/ is not there, and fails otherwise.
func TestPHPShadowCopyLeavesOutVendor(t *testing.T) {
	root := fixture.Committed(t, map[string]string{".gitignore": "vendor/\n", "calc.toy": "add() {\n\techo $(($1 + $2))\n}\n", "calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"})
	fixture.WriteFile(t, filepath.Join(root, "vendor", "autoload.toy"), "\n")
	prefix := `TODD_EXEC=[ ! -e vendor ] && echo 'pass test_add' && exit 0; false`

	got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, vendoredToy{}, runner.ConfigFrom([]string{"TODD_TEST_TIMEOUT=60s", prefix}), root, "HEAD")

	if got.Verdict != "allow" || got.Cause != "green" {
		t.Errorf("got %s %q (%s), want allow green", got.Verdict, got.Cause, got.Reason)
	}
}
