package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A checkpoint's base must be a tree-ish git knows in the project (#276).
func TestKnownBase(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"go.mod": "module calc\n"})
	head, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	for base, want := range map[string]bool{strings.TrimSpace(string(head)): true, "nope": false} {
		if got := (Adapter{}).Knows(root, base); got != want {
			t.Errorf("%s: got %v, want %v", base, got, want)
		}
	}
}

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
