package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/s0enke/todd/internal/toddignore"
)

// An entry CopyTree cannot stat stops the copy with that error: here its
// path is longer than the OS takes, which root cannot override either.
func TestCopyTreeEntryTooLong(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "s")
	deep := src
	for len(deep) < 3850 {
		deep = filepath.Join(deep, strings.Repeat("d", 200))
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(deep)
	if err := os.Mkdir(strings.Repeat("e", 255), 0o755); err != nil {
		t.Fatal(err)
	}

	err := CopyTree(toddignore.VCS, src, filepath.Join(base, "c"))

	if !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Errorf("got %v, want the path too long", err)
	}
}
