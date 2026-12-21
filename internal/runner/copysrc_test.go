package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/toddignore"
)

// CopyTree copies a src that is a file as that file (copyIgnored's case),
// and a src that is a symlink as the link, not what it points to (#453).
func TestCopyTreeOfAFileOrALink(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".env")
	if err := os.WriteFile(file, []byte("K=v\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("real", filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()

	if err := CopyTree(toddignore.VCS, file, filepath.Join(dst, ".env")); err != nil {
		t.Fatal(err)
	}
	if err := CopyTree(toddignore.VCS, filepath.Join(dir, "link"), filepath.Join(dst, "link")); err != nil {
		t.Fatal(err)
	}

	b, err := os.ReadFile(filepath.Join(dst, ".env"))
	info, _ := os.Stat(filepath.Join(dst, ".env"))
	if err != nil || string(b) != "K=v\n" || info.Mode().Perm() != 0o600 {
		t.Errorf("a file: %q, %v; want K=v, mode 0600", b, err)
	}
	if link, err := os.Readlink(filepath.Join(dst, "link")); err != nil || link != "real" {
		t.Errorf("a link: %q, %v; want the link to real", link, err)
	}
}
