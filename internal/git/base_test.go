package git

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A lock file that differs from the base's may not match the mounted vendor
// folder (#287); git failing tells no difference.
func TestLockDiffers(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"composer.lock": "a\n"})
	if LockDiffers(root, "HEAD", "composer.lock") {
		t.Error("unchanged: got differs")
	}
	if LockDiffers(root, "nope", "composer.lock") {
		t.Error("a base git does not know: got differs")
	}
	if err := os.WriteFile(filepath.Join(root, "composer.lock"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !LockDiffers(root, "HEAD", "composer.lock") {
		t.Error("changed: got no difference")
	}
}
