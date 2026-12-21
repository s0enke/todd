package cycle

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Show gives file as it is at rev, read from root, a subdir of the repo
// here; not as it is on disk (#1664).
func TestShowReadsTheFileAtRevFromRoot(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"sub/a.txt": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "sub", "a.txt"), "a2\n")

	got, err := Show("HEAD", "a.txt", filepath.Join(root, "sub"))

	if err != nil || string(got) != "a\n" {
		t.Errorf("got %q, %v; want %q, no error", got, err, "a\n")
	}
}

// A file rev lacks is an error (#1664).
func TestShowOfAFileRevLacksFails(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "a\n"})

	if got, err := Show("HEAD", "b.txt", root); err == nil {
		t.Errorf("got %q and no error, want an error", got)
	}
}
