package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/toddignore"
)

// ShadowWith removes before it writes, and no step reads map order
// (roborev 2113 #3): a directory the record had, now a file, is set back,
// in every run. Go's map order changes from range to range, so it runs
// twenty times.
func TestShadowWithRemovesFirst(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"d": "now a file\n"})
	for range 20 {
		shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"d": Removed, "d/x": "c\n"})
		b, err := os.ReadFile(filepath.Join(shadow, "d", "x"))
		_ = os.RemoveAll(shadow)
		if problem != "" || err != nil || string(b) != "c\n" {
			t.Fatalf("problem %q, d/x %q, %v; want d/x set back", problem, b, err)
		}
	}
}

// A file the record had, now a directory with a file, stays a problem in
// every run: removing d/x leaves the directory d, so d can't be written.
func TestShadowWithFileOverADirectory(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"d/x": "x\n"})
	for range 20 {
		shadow, problem := ShadowWith(toddignore.VCS, root, map[string]string{"d": "was a file\n", "d/x": Removed})
		_ = os.RemoveAll(shadow)
		if problem == "" || shadow != "" {
			t.Fatalf("got shadow %q, no problem; want the problem of writing d", shadow)
		}
	}
}
