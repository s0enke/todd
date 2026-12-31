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

// A file that is no code, changed since the last green, is set back in
// the last green's tree to its content there, as the copy (Tree) has it:
// the record keeps what HEAD does not have (#1624).
func TestLastGreenMappedSetsBackAFileThatIsNoCode(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "1\n"})
	files := map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "2\n"}
	r, _ := Next(toy.Toy{}, Record{}, files, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, atHead(repo, root, r, files)); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "3\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests+"test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")

	problem := LastGreenMapped(runwire.Kept, repo, dataDeps{}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"2\n"}}) {
		t.Errorf("problem %q, map's deps %v; want none, a.txt as at the last green, 2", problem, m.Deps)
	}
}
