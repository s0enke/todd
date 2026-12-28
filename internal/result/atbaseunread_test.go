package result

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// unreadFrom is a port whose reads of a file at a revision fail from the
// at-th on.
type unreadFrom struct {
	vcs.VCS
	at    int
	asked *int
}

func (u unreadFrom) File(root, rev, name string) ([]byte, error) {
	if *u.asked++; *u.asked >= u.at {
		return nil, errors.New("fatal: a lock")
	}
	return u.VCS.File(root, rev, name)
}

// A file that git fails to read at the base is a problem, and no unit runs:
// neither in a copy without the file (the first read), nor with a result
// stored under the key of a tree without it (the second, #2162).
func TestAtBaseWithoutAFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTest, "a.txt": "1\n"})
	fixture.WriteFile(t, filepath.Join(root, "a.txt"), "2\n")
	for _, at := range []int{1, 2} {
		var names [][]string
		l := atBaseNames{namesStored{namesSeen{names: &names}}}
		c := config()
		c.Cache = t.TempDir()
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}

		_, problem := atBase(unreadFrom{git.Adapter{}, at, new(int)}, l, c, root, cycle.Rev("HEAD"))([]lang.Unit{{Package: ".", Test: "test_add"}})

		if want := "git could not read a.txt at the last green (fatal: a lock): run the same step again"; problem != want {
			t.Errorf("read %d failed: problem %q, want %q", at, problem, want)
		}
		if len(names) != 0 {
			t.Errorf("read %d failed: runs %v, want none", at, names)
		}
	}
}
