package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// SetFile sets one file of a copy (#1963): a link becomes a regular file with
// the mode 0644 and what it points to stays; Removed removes the link.
func TestSetFileReplacesALink(t *testing.T) {
	dir, outside := t.TempDir(), filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(outside, []byte("outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	at := filepath.Join(dir, "a_test.toy")
	if err := os.Symlink(outside, at); err != nil {
		t.Fatal(err)
	}

	if err := SetFile(dir, "a_test.toy", "now\n"); err != nil {
		t.Fatal(err)
	}

	if fi, err := os.Lstat(at); err != nil || fi.Mode() != 0o644 {
		t.Errorf("a_test.toy: %v, %v; want a regular file, mode 0644", fi, err)
	}
	for path, want := range map[string]string{at: "now\n", outside: "outside\n"} {
		if b, err := os.ReadFile(path); string(b) != want {
			t.Errorf("%s = %q, %v; want %q", path, b, err, want)
		}
	}
	if err := SetFile(dir, "a_test.toy", Removed); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(at); !os.IsNotExist(err) {
		t.Errorf("a_test.toy is not removed (%v)", err)
	}
}
