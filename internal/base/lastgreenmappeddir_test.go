package base

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// A changed path that is a directory on disk (an embedded repo, which git
// lists as "sub/") is left out of the last green's tree, as before #1624:
// keyed removed, the map run would fail on it (roborev 2086).
func TestLastGreenMappedLeavesOutADirectory(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	files := map[string]string{"calc.toy": calc, "calc_test.toy": tests}
	root, repo := vcstest.Committed(t, files)
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "sub", "f.txt"), "f\n")
	fixture.WriteFile(t, filepath.Join(root, "zz.toy"), "new\n") // after "sub/": still left out
	repo.Paths = append(repo.Paths, "sub/", "zz.toy")

	problem := LastGreenMapped(runwire.Kept, repo, depsOf{argv: []string{"sh", "-c", "cat zz.toy || echo none"}}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"none\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, no zz.toy", problem, m.Deps)
	}
}
