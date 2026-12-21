package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// anywhereReachLister is reachLister whose listing succeeds in any dir.
type anywhereReachLister struct{ reachLister }

func (anywhereReachLister) DepsCommand() []string { return []string{"echo", "# uses lib"} }

// A tree that cannot be copied gives no reach (#1390): unknown, never the
// reach listed in todd's own dir, which lacks the edit.
func TestListReachOfAnUncopiedTreeIsNone(t *testing.T) {
	root := filepath.Join(t.TempDir(), "missing")
	c := runner.Config{TestTimeout: time.Minute}

	if reach := ListReachBy(git.Adapter{}, anywhereReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."}); reach != nil {
		t.Errorf("reach %v, want none", reach)
	}
}
