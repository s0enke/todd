package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A directory symlink the last green had stays in its tree: the record
// has no entry of it, so it is listed as changed (roborev 2098 #1). Files
// names it as it names an untracked one: a contract row pins each.
func TestLastGreenMappedKeepsATrackedDirectorySymlink(t *testing.T) {
	root, repo := lastGreenIn(t, nil)
	target := t.TempDir()
	fixture.WriteFile(t, filepath.Join(target, "f.txt"), "f\n")
	if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	repo.Paths = append(repo.Paths, "link")

	problem := LastGreenMapped(runwire.Kept, repo, depsOf{argv: []string{"sh", "-c", "cat link/f.txt || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"f\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, the link kept", problem, m.Deps)
	}
}

// A new symlink in place of a recorded directory, to the same files,
// stays: removed, the copy would have neither (roborev 2098 #2).
func TestLastGreenMappedKeepsALinkThatReplacedADirectory(t *testing.T) {
	root, repo := lastGreenIn(t, map[string]string{"fixtures/input.txt": "i\n"})
	if err := os.RemoveAll(filepath.Join(root, "fixtures")); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	fixture.WriteFile(t, filepath.Join(target, "input.txt"), "i\n")
	if err := os.Symlink(target, filepath.Join(root, "fixtures")); err != nil {
		t.Fatal(err)
	}
	repo.Paths = append(repo.Paths, "fixtures")

	problem := LastGreenMapped(runwire.Kept, repo, depsOf{argv: []string{"sh", "-c", "cat fixtures/input.txt || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"i\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, fixtures/input.txt", problem, m.Deps)
	}
}
