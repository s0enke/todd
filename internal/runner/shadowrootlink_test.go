package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// A link on the shadow's own path, as /var on macOS, is no link under the
// shadow: ShadowWith sets a nested file with no problem (roborev 2128).
func TestShadowWithSetsAFileWhenTheShadowLiesUnderALink(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"keep": "k\n"})
	tmp := filepath.Join(t.TempDir(), "tmp")
	if err := os.Symlink(t.TempDir(), tmp); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", tmp)

	shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"a/b": "new\n"})
	if problem != "" {
		t.Fatalf("problem = %q, want none", problem)
	}
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })
	if got, err := os.ReadFile(filepath.Join(shadow, "a", "b")); err != nil || string(got) != "new\n" {
		t.Fatalf("a/b = %q, %v; want \"new\\n\"", got, err)
	}
}
