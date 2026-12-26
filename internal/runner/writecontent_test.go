package runner

import (
	"os"
	"path/filepath"
	"testing"
)

// WriteContent writes a files-map value to path, removes the file for
// Removed, and never writes the marker as content (#1224).
func TestSetFileOnePath(t *testing.T) {
	dir := t.TempDir()
	kept, gone, never := filepath.Join(dir, "a", "kept.toy"), filepath.Join(dir, "gone.toy"), filepath.Join(dir, "never.toy")
	if err := os.WriteFile(gone, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for path, content := range map[string]string{kept: "y\n", gone: Removed, never: Removed} {
		if err := setFile(path, content, 0o644); err != nil {
			t.Errorf("WriteContent(%s): %v", path, err)
		}
	}

	if b, err := os.ReadFile(kept); err != nil || string(b) != "y\n" {
		t.Errorf("kept.toy: %q, %v; want y", b, err)
	}
	for path, mode := range map[string]os.FileMode{kept: 0o644, filepath.Dir(kept): 0o755} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm() != mode {
			t.Errorf("%s: %v, %v; want mode %v", path, info, err, mode)
		}
	}
	for _, path := range []string{gone, never} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("%s: %v; want removed", path, err)
		}
	}
	if err := setFile(filepath.Join(kept, "under-a-file.toy"), "z\n", 0o644); err == nil {
		t.Error("WriteContent under a file: no error")
	}
	if err := setFile(filepath.Join(dir, "a"), Removed, 0o644); err == nil {
		t.Error("WriteContent removing a folder with a file in it: no error")
	}
}
