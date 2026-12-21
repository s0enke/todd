package check

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	gitpkg "github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A base copy whose changes git cannot list is a problem (#562, roborev
// 466): a copy of the dirty tree would pass for the base.
func TestBaseCopyWithoutGitDiff(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	root := fixture.Committed(t, map[string]string{"calc.toy": "a\n"})
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "b\n")
	bin := t.TempDir() // a git whose diff fails
	fixture.WriteFile(t, filepath.Join(bin, "git"), "#!/bin/sh\nif [ \"$1\" = diff ]; then exit 128; fi\nexec "+git+" \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	dir, done, problem := baseCopy(gitpkg.Adapter{}, toy.Toy{}, root, "HEAD")

	if want := "git could not list the changes since HEAD"; problem != want {
		if done != nil {
			done()
		}
		t.Errorf("got a copy at %q, problem %q; want %q", dir, problem, want)
	}
}
