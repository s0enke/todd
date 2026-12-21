package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// A link set back while its target is removed reads what was set (roborev
// 2125): the link becomes a regular file (#1534), so the removal of its
// target can't take what was written.
func TestShadowWithSetsALinkWhoseTargetIsRemoved(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"z": "new\n"})
	if err := os.Symlink("z", filepath.Join(root, "flag")); err != nil {
		t.Fatal(err)
	}
	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"flag": "old\n", "z": Removed})
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })
	b, err := os.ReadFile(filepath.Join(shadow, "flag"))
	if problem != "" || err != nil || string(b) != "old\n" {
		t.Fatalf("problem %q, flag %q, %v; want flag set back", problem, b, err)
	}
}
