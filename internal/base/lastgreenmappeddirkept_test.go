package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// lastGreenOf commits files with calc.toy and its test, and saves the
// record of that tree as the last green.
func lastGreenOf(t *testing.T, more map[string]string) string {
	t.Helper()
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	}
	for f, c := range more {
		files[f] = c
	}
	root := fixture.Committed(t, files)
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	return root
}

// A file of the last green that is a directory now is no directory new
// since: the map is of the tree with that file, or there is none
// (roborev 2092).
func TestLastGreenMappedKeepsAFileADirectoryReplaced(t *testing.T) {
	root := lastGreenOf(t, map[string]string{"data.txt": "d\n"})
	if err := os.Remove(filepath.Join(root, "data.txt")); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "data.txt", "f"), "f\n")

	problem := LastGreenMapped(git.Adapter{}, depsOf{argv: []string{"sh", "-c", "cat data.txt || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(toy.Toy{}, runner.LoadConfig(), root)
	if problem == "" && !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"d\n"}}) {
		t.Errorf("no problem, map's deps %v; want a problem or data.txt as at the last green", m.Deps)
	}
}

// A symlink new since that points at a directory stays as on disk, as on
// main: the record has no links, and a link the last green had looks the
// same (roborev 2098, a known limit).
func TestLastGreenMappedKeepsADirectorySymlink(t *testing.T) {
	root := lastGreenOf(t, nil)
	target := t.TempDir()
	fixture.WriteFile(t, filepath.Join(target, "f.txt"), "f\n")
	if err := os.Symlink(target, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}

	problem := LastGreenMapped(git.Adapter{}, depsOf{argv: []string{"sh", "-c", "cat link/f.txt || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"f\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, the link kept", problem, m.Deps)
	}
}
