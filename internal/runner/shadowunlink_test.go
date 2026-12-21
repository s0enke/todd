package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// A link ShadowWith can't remove is a problem, and nothing is written
// through it (roborev 2140 #1).
func TestShadowWithWritesNothingThroughALinkItCannotRemove(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"keep": "k\n"})
	target := filepath.Join(t.TempDir(), "target")
	if err := os.WriteFile(target, []byte("now\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	unlink = func(string) error { return errors.New("read-only") }
	t.Cleanup(func() { unlink = os.Remove })

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"alias": "old\n"})

	if problem == "" {
		_ = os.RemoveAll(shadow)
		t.Error("no problem, want one")
	}
	if got, _ := os.ReadFile(target); string(got) != "now\n" {
		t.Errorf("target = %q, want \"now\\n\"", got)
	}
}
