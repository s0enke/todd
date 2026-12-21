package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/toddignore"
)

// A base copy holds the files as git shows them at the base, also in a
// folder gone since, without the new ones and without .git; done removes
// it (#562). A project that cannot be copied is a problem.
func TestBaseCopy(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "a\n", "sub/old.toy": "o\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "b\n")
	fixture.WriteFile(t, filepath.Join(root, "new.toy"), "n\n")
	fixture.WriteFile(t, filepath.Join(root, "a.toy"), "s\n") // staged: git names it before calc.toy
	if out, err := exec.Command("git", "-C", root, "add", "a.toy").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	if err := os.RemoveAll(filepath.Join(root, "sub")); err != nil {
		t.Fatal(err)
	}

	dir, done, problem := baseCopy(toddignore.VCS, toy.Toy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	for name, want := range map[string]string{"calc.toy": "a\n", "sub/old.toy": "o\n"} {
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != want {
			t.Errorf("%s: got %q (%v), want %q", name, b, err, want)
		}
	}
	for _, name := range []string{"a.toy", "new.toy", ".git"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("%s: in the copy (%v)", name, err)
		}
	}
	done()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the copy stays after done (%v)", err)
	}

	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone")) // git lists the changes, the copy fails
	if _, _, problem := baseCopy(toddignore.VCS, toy.Toy{}, root, "HEAD"); !strings.HasPrefix(problem, "todd could not copy the project (") {
		t.Errorf("a project that cannot be copied: problem %q, want the copy's", problem)
	}
}
