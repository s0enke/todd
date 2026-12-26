package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// listsAt is a port whose .toddignore of the project at root lists files.
type listsAt struct {
	vcs.VCS
	root  string
	files map[string]bool
}

func (v listsAt) IgnoredBy(root, _ string) map[string]bool {
	if root != v.root {
		return nil
	}
	return v.files
}

// An ignored file that the project's .toddignore lists too is not read (Q78):
// one that cannot be read, here as it is not on disk, is no problem of the
// base copy, and the other ignored files are there (#1963, roborev 4300).
func TestBaseCopyReadsNoListedFile(t *testing.T) {
	root := t.TempDir()
	project, _ := vcstest.State{Tracked: []string{"a.toy"}, Ignored: []string{"d/env", "gen/a", "gen/b"}, IgnoredDirs: []string{"gen/"}}.Memory(t, root)
	fixture.WriteFile(t, filepath.Join(root, "gen", "a"), "a\n")
	fixture.WriteFile(t, filepath.Join(root, "gen", "b"), "b\n")
	port := listsAt{project, root, map[string]bool{"d/env": true, "gen/a": true}}

	dir, done, problem := baseCopy(port, toy.Toy{}, root, "HEAD")

	if problem != "" {
		t.Fatalf("problem %q, want none", problem)
	}
	defer done()
	has(t, filepath.Join(dir, "gen", "b"), "b\n")
	if _, err := os.Lstat(filepath.Join(dir, "gen", "a")); !os.IsNotExist(err) {
		t.Errorf("the copy has the listed gen/a (%v)", err)
	}
}

// The problem names an ignored file by its path in the project (#1963).
func TestBaseCopyNamesTheWholePath(t *testing.T) {
	root := t.TempDir()
	project, _ := vcstest.State{Tracked: []string{"a.toy"}, Ignored: []string{"config/local/.env"}}.Memory(t, root)

	_, _, problem := baseCopy(project, toy.Toy{}, root, "HEAD")

	if !strings.HasPrefix(problem, "todd could not copy the project (") || !strings.Contains(problem, " config/local/.env:") {
		t.Errorf("problem %q, want one that names config/local/.env", problem)
	}
}
