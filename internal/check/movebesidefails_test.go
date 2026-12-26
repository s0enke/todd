package check

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A dir that cannot be read, and the first file that cannot be moved, are
// moveBeside's error (#1963, roborev 4300).
func TestMoveBesideGivesTheFirstError(t *testing.T) {
	from, none := t.TempDir(), filepath.Join(t.TempDir(), "none")
	fixture.WriteFile(t, filepath.Join(from, "a"), "a\n")
	fixture.WriteFile(t, filepath.Join(from, "b"), "b\n")

	if err := moveBeside(none, t.TempDir()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("from a dir that is not there: %v, want that", err)
	}
	var moved *os.LinkError
	if err := moveBeside(from, none); !errors.As(err, &moved) || moved.Old != filepath.Join(from, "a") {
		t.Errorf("to a dir that is not there: %v, want the error of a", err)
	}
}

// A file that cannot be moved below a dir that both have is an error too:
// here its new path is longer than the OS takes.
func TestMoveBesideGivesTheErrorBelow(t *testing.T) {
	to := t.TempDir()
	for len(to) < 3850 {
		to = filepath.Join(to, strings.Repeat("d", 200))
	}
	if err := os.MkdirAll(filepath.Join(to, "d"), os.ModePerm); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	fixture.WriteFile(t, filepath.Join("from", "d", strings.Repeat("e", 255)), "e\n")

	if err := moveBeside("from", to); !errors.Is(err, syscall.ENAMETOOLONG) {
		t.Errorf("got %v, want the path too long", err)
	}
}

// An ignored file that is copied but cannot be moved is copyIgnored's error.
func TestCopyIgnoredGivesTheErrorOfTheMove(t *testing.T) {
	root := t.TempDir()
	port, _ := vcstest.State{Ignored: []string{"env"}}.Memory(t, root)
	fixture.WriteFile(t, filepath.Join(root, "env"), "e\n")

	if err := copyIgnored(port, toy.Toy{}, root, filepath.Join(t.TempDir(), "none")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got %v, want the dir that is not there", err)
	}
}
