package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// The way out of the problem of TestShadowWithChangesNothingUnderALink
// works (Q135): with d put back as a regular file, as at the last green,
// the same change gives no problem and the file outside stays.
func TestShadowWithSetsTheChangeAfterTheLinkIsPutBack(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"keep": "k\n", "d": "now\n"})
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "x"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	shadow, problem := ShadowWith(root, map[string]string{"d": "old\n", "d/x": Removed})
	if problem != "" {
		t.Fatalf("problem = %q, want none", problem)
	}
	t.Cleanup(func() { _ = os.RemoveAll(shadow) })
	if got, err := os.ReadFile(filepath.Join(shadow, "d")); err != nil || string(got) != "old\n" {
		t.Fatalf("d = %q, %v; want \"old\\n\"", got, err)
	}
	if _, err := os.Stat(filepath.Join(outside, "x")); err != nil {
		t.Fatalf("outside x: %v, want it kept", err)
	}
}
