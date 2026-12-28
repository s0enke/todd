package check

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/vcs"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// lockChanged is a project's port that names deps.lock as changed, and that
// ends each question with its error.
type lockChanged struct {
	vcs.VCS
	list, read, ignored error
}

func (l lockChanged) ChangedIn(_, _, _, _ string) ([]string, error) {
	return []string{"deps.lock"}, l.list
}

func (l lockChanged) File(_, _, _ string) ([]byte, error) { return nil, l.read }

func (l lockChanged) Ignored(string) ([]string, error) { return []string{"env"}, l.ignored }

// The view cannot tell whether a file differs when git fails to list the
// changes or to read the base: it passes the error on. A path that the base
// has not, or has as no file, is an answer (#2163).
func TestTreeViewDiffersTellsAFailure(t *testing.T) {
	lock := errors.New("fatal: a lock")
	for name, c := range map[string]struct {
		list, read error
		files      []string // the files of the tree
		want       bool
		err        error
	}{
		"no list":                         {list: lock, files: []string{"deps.lock"}, err: lock},
		"no read":                         {read: lock, files: []string{"deps.lock"}, err: lock},
		"no read of a file the tree lost": {read: lock, err: lock},
		"a lost base":                     {read: vcs.ErrNoCommit, files: []string{"deps.lock"}, err: vcs.ErrNoCommit},
		"new in the tree":                 {read: fs.ErrNotExist, files: []string{"deps.lock"}, want: true},
		"no file at the base":             {read: vcs.ErrNoFile, files: []string{"deps.lock"}, want: true},
		"in neither":                      {read: fs.ErrNotExist},
	} {
		v := treeView{VCS: lockChanged{list: c.list, read: c.read}, dir: t.TempDir(), root: "/repo", files: c.files}

		if got, err := v.Differs(v.dir, "HEAD", "deps.lock"); got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%s: got %v, %v; want %v, %v", name, got, err, c.want, c.err)
		}
	}
}

// The view passes on that the project cannot list its ignored files, and
// names none (#2163).
func TestTreeViewIgnoredTellsAFailure(t *testing.T) {
	lock := errors.New("fatal: a lock")
	v := treeView{VCS: lockChanged{ignored: lock}, dir: t.TempDir(), root: "/repo"}
	fixture.WriteFile(t, filepath.Join(v.dir, "env"), "e\n")

	if got, err := v.Ignored(v.dir); len(got) != 0 || !errors.Is(err, lock) {
		t.Errorf("got %q, %v; want none and %v", got, err, lock)
	}
}

// ignoresNothing is a port that cannot list the ignored files.
type ignoresNothing struct{ vcstest.Memory }

func (ignoresNothing) Ignored(string) ([]string, error) { return nil, errors.New("fatal: a lock") }

// A copy of the base without the ignored files is a problem: a test that needs
// one would fail there, or check nothing (#2163).
func TestBaseCopyWithoutTheListOfIgnoredFiles(t *testing.T) {
	root := t.TempDir()
	project, _ := vcstest.State{Tracked: []string{"a.toy"}}.Memory(t, root)

	_, done, problem := baseCopy(ignoresNothing{project}, toy.Toy{}, root, "HEAD")

	if done != nil {
		done()
		t.Error("a copy, want none")
	}
	if !strings.Contains(problem, "fatal: a lock") {
		t.Errorf("problem %q, want git's message", problem)
	}
}
