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

// dirReachLister is toy whose listing names packages apart from their
// dirs: a dir's tests link the dir and each "# uses <pkg>" line's package,
// which lives in internal/<pkg>.
type dirReachLister struct{ toy.Toy }

func (dirReachLister) DepsCommand() []string { return []string{"cat", "calc_test.toy"} }

func (dirReachLister) TestDeps(stdout []byte, dir string) (map[string]bool, error) {
	deps := map[string]bool{"example/" + dir: true}
	for _, line := range strings.Split(string(stdout), "\n") {
		if pkg, ok := strings.CutPrefix(line, "# uses "); ok {
			deps["example/"+pkg] = true
		}
	}
	return deps, nil
}

func (dirReachLister) TestDepDirs(stdout []byte, dir string) (map[string]bool, error) {
	dirs := map[string]bool{dir: true}
	for _, line := range strings.Split(string(stdout), "\n") {
		if pkg, ok := strings.CutPrefix(line, "# uses "); ok {
			dirs["internal/"+pkg] = true
		}
	}
	return dirs, nil
}

// The reach is by dir, as the listing gives it (#1389): no import path,
// which only an older map could place.
func TestListReachIsByDir(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc_test.toy": ". ./calc.toy\n"})
	c := runner.Config{TestTimeout: time.Minute}

	reach := ListReachBy(git.Adapter{}, dirReachLister{}, c, root, "calc_test.toy", "# uses lib\n", []string{"."})

	if want := map[string]bool{".": true, "internal/lib": true}; !maps.Equal(reach["."], want) {
		t.Errorf("reach %v, want . reaching %v", reach, want)
	}
}
