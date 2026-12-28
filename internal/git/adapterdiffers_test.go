package git

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Differs says a tracked file differs on disk from rev, a commit or a tree;
// false for a file git does not track (#1670).
func TestAdapterDiffersFromARev(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"same.lock": "a\n", "changed.lock": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "changed.lock"), "b\n")
	fixture.WriteFile(t, filepath.Join(root, "new.lock"), "a\n")
	for _, c := range []struct {
		rev, name string
		want      bool
	}{
		{"HEAD", "changed.lock", true},
		{"HEAD", "same.lock", false},
		{"HEAD", "new.lock", false},
		{"HEAD^{tree}", "changed.lock", true},
	} {
		if got, err := (Adapter{}).Differs(root, c.rev, c.name); got != c.want || err != nil {
			t.Errorf("Differs(%q, %q) = %v, %v; want %v", c.rev, c.name, got, err, c.want)
		}
	}
}
