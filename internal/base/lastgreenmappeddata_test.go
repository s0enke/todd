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

// dataDeps is toy whose dependency list is a.txt as the tree it runs in
// has it: package p depends on it.
type dataDeps struct{ toy.Toy }

func (dataDeps) DepsCommand() []string { return []string{"cat", "a.txt"} }

func (dataDeps) ParseDeps(stdout []byte) (map[string][]string, error) {
	return map[string][]string{"p": {string(stdout)}}, nil
}

// A file that is no code, changed since the last green, stays in the
// last green's tree as it is on disk: the record holds no content of it
// (roborev 1825), nor does HEAD (#1624). The code files changed after it
// are set back.
func TestLastGreenMappedKeepsAChangedFileThatIsNoCode(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "0\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "1\n"}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), tests+"test_more() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n")

	problem := LastGreenMapped(runwire.Kept, repo, dataDeps{}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	want, _ := toy.Toy{}.Tests([]byte(tests))
	if problem != "" || !reflect.DeepEqual(m.Deps, map[string][]string{"p": {"2\n"}}) || !reflect.DeepEqual(m.Tree.Tests["calc_test.toy"].Tests, want) {
		t.Errorf("problem %q, map's deps %v, tests %v; want none, a.txt as on disk, the last green's %v", problem, m.Deps, m.Tree.Tests["calc_test.toy"].Tests, want)
	}
}

// A production file changed since the last green is set back in its
// tree, after a file that is no code.
func TestLastGreenMappedSetsBackAChangedProductionFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	tests := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root, repo := vcstest.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "1\n"})
	r, _ := Next(toy.Toy{}, Record{}, map[string]string{"calc.toy": calc, "calc_test.toy": tests, "a.txt": "1\n"}, Step{Allowed: true, Green: true, Judged: true})
	if err := Save(root, r); err != nil {
		t.Fatal(err)
	}
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), "add() {\n\techo $(($2 + $1))\n}\n")

	problem := LastGreenMapped(runwire.Kept, repo, dataDeps{}, runner.LoadConfig(), root)

	m, _ := Map(runwire.Kept, toy.Toy{}, runner.LoadConfig(), root)
	if problem != "" || m.Tree.Files["calc.toy"] != r.Files["calc.toy"] {
		t.Errorf("problem %q, map's calc.toy %s; want none, the last green's %s", problem, m.Tree.Files["calc.toy"], r.Files["calc.toy"])
	}
}
