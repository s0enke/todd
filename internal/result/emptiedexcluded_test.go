package result

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The only test file of the project leaves the build and loses its tests too
// (#2201), by the edit or on disk before it: the file names no test any more,
// but all tests still say that the project has none (#277).
func TestStateOfAnEmptiedTestFileNoBuildHas(t *testing.T) {
	const file, emptied = "checks/checks_test.toy", "#toy:build ignore\n"
	for _, c := range []struct {
		name       string
		disk, edit map[string]string
	}{
		{"by the edit", nil, map[string]string{file: emptied}},
		{"on disk", map[string]string{file: emptied}, map[string]string{"calc.toy": toySwap}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy": toyCalc,
				file:       ". ./calc.toy\ntest_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n",
			})
			base.Of(git.Adapter{}, toy.Toy{}, root)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %+v, problem %q", s, problem)
			}
			for f, content := range c.disk {
				fixture.WriteFile(t, filepath.Join(root, f), content)
			}

			s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, c.edit, false)

			if problem != "" || s.Result != lang.Amber || s.Cause != "zero-tests" {
				t.Errorf("got %v %q, problem %q; want amber zero-tests", s.Result, s.Cause, problem)
			}
		})
	}
}
