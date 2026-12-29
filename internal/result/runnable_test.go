package result

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
)

// A package can have another name now, as after an edit of the module line in
// go.mod (#2201). A unit with the old name of a dir that still has files is
// not without tests to run: every test runs. The old name is the one that
// the map has, or the one that todd builds for a new package.
func TestRunnableUnitsOfARenamedPackage(t *testing.T) {
	pkgs := map[string]string{"old/app": "app"}
	for _, c := range []struct {
		name  string
		pkgs  map[string]string
		names map[string]string
		pkg   string
		want  []lang.Unit
	}{
		{"the map has it", pkgs, map[string]string{"app/a.x": "new/app"}, "old/app", nil},
		{"the map has it at the root", map[string]string{"old": "."}, map[string]string{"main.x": "new"}, "old", nil},
		{"it is new", pkgs, map[string]string{"app/a.x": "new/app", "gen/g.x": "new/gen"}, "old/gen", nil},
		{"it is new, and no file of its dir has a name", pkgs, map[string]string{"app/a.x": "new/app"}, "old/gen", []lang.Unit{}},
		{"the map has it, and no file of its dir has a name", pkgs, map[string]string{"gen/g.x": "old/gen"}, "old/app", []lang.Unit{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range []string{"main.x", "app/a.x", "gen/g.x"} {
				fixture.WriteFile(t, filepath.Join(dir, f), "x\n")
			}

			got, problem := runnableUnits(namer{list: "true", names: c.names}, config(), dir, c.pkgs, []lang.Unit{{Package: c.pkg}})

			if problem != "" || !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %#v, problem %q; want %#v", got, problem, c.want)
			}
		})
	}
}

// The problem of a tree that todd cannot read says what todd did and what to
// do next.
func TestRunnableUnitsUnreadableTreeHasAWayOut(t *testing.T) {
	_, problem := runnableUnits(namer{list: "true"}, config(), filepath.Join(t.TempDir(), "gone"), nil, []lang.Unit{{Package: "app"}})

	for _, want := range []string{"cannot read its copy of the project", "no such file or directory", "(Q104)", "make the edit again"} {
		if !strings.Contains(problem, want) {
			t.Errorf("problem %q, want it to have %q", problem, want)
		}
	}
}
