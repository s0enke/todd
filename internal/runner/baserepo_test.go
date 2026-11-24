package runner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// BaseRepo runs argv in a throwaway git repo whose HEAD holds the files of
// .todd-base, with the files .todd-new lists added, so `git diff HEAD` is
// the change. The repo and both inputs are gone when argv ends, and the
// run keeps argv's exit code.
func TestBaseRepoRunsAgainstTheBase(t *testing.T) {
	dir := t.TempDir()
	if err := WriteFiles(dir, map[string][]byte{
		"go.mod":                  []byte("module calc\n"),
		"calc/sub.go":             []byte("package calc\n"),
		"calc/calc.go":            []byte("package calc\n\nvar x = 1\n"),
		"calc/mul.go":             []byte("package calc\n"),
		".todd-base/calc/calc.go": []byte("package calc\n"),
		".todd-new":               []byte("calc/mul.go\x00"),
	}); err != nil {
		t.Fatal(err)
	}

	argv := BaseRepo([]string{"sh", "-c", "git diff --name-only HEAD > seen; exit 3"})
	run := exec.Command(argv[0], argv[1:]...)
	run.Dir = dir
	err := run.Run()

	if exit := new(exec.ExitError); !errors.As(err, &exit) || exit.ExitCode() != 3 {
		t.Errorf("run: got %v, want exit 3", err)
	}
	if seen, _ := os.ReadFile(filepath.Join(dir, "seen")); string(seen) != "calc/calc.go\ncalc/mul.go\n" {
		t.Errorf("git diff saw %q, want the changed and the new file", seen)
	}
	for _, left := range []string{".git", ".todd-base", ".todd-new"} {
		if _, err := os.Stat(filepath.Join(dir, left)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s left behind (%v)", left, err)
		}
	}
}
