package mutation

import (
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// reachLister is toy with a dependency listing per package's tests: its
// listing prints the test file, and the packages a dir's tests link are
// the dir and each "# uses <pkg>" line of it.
type reachLister struct{ toy.Toy }

func (reachLister) DepsCommand() []string { return []string{"cat", "calc_test.toy"} }

func (reachLister) TestDeps(stdout []byte, dir string) (map[string]bool, error) {
	deps := map[string]bool{dir: true}
	for _, line := range strings.Split(string(stdout), "\n") {
		if pkg, ok := strings.CutPrefix(line, "# uses "); ok {
			deps[pkg] = true
		}
	}
	return deps, nil
}

// TestDepDirs are TestDeps: the fake's packages are named by their dirs.
func (r reachLister) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	return r.TestDeps(stdout, dir)
}

// The reach is listed from the tree with the edit in place (#1390): a test
// edit that adds an import reaches the newly imported package, which the
// tree before the edit does not.
func TestListReachHoldsANewImport(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\n",
	})
	c := runner.Config{TestTimeout: time.Minute}

	reach := ListReachBy(git.Adapter{}, reachLister{}, c, root, "calc_test.toy", "# uses lib\n. ./calc.toy\n", []string{"."})

	if want := map[string]bool{".": true, "lib": true}; !maps.Equal(reach["."], want) {
		t.Errorf("reach %v, want . reaching %v", reach, want)
	}
}
