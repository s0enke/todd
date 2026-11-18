package fixture

import (
	"os"
	"path/filepath"
	"testing"
)

// helpers counts the Helper calls of the test it wraps.
type helpers struct {
	testing.TB
	n int
}

func (h *helpers) Helper() { h.n++ }

// Committed and WriteFile are test helpers: a failure in them is reported
// at the caller's line.
func TestFixturesAreHelpers(t *testing.T) {
	w := &helpers{TB: t}
	WriteFile(w, filepath.Join(t.TempDir(), "f"), "")
	c := &helpers{TB: t}
	Committed(c, map[string]string{"f": ""})

	if w.n != 1 || c.n != 2 {
		t.Errorf("Helper calls: WriteFile %d, Committed %d (with its one WriteFile); want 1, 2", w.n, c.n)
	}
}

// WriteFile makes dirs anyone may enter and files anyone may read, none
// executable: what a umask clears are write bits.
func TestWriteFileModes(t *testing.T) {
	dir := t.TempDir()

	WriteFile(t, filepath.Join(dir, "d", "f"), "")

	for path, want := range map[string]os.FileMode{filepath.Join(dir, "d"): 0o555, filepath.Join(dir, "d", "f"): 0o444} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0o555 != want {
			t.Errorf("%s: %v (%v), want read/exec bits %v", path, info.Mode().Perm(), err, want)
		}
	}
}
