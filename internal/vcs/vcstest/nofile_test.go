package vcstest

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// A dir and a submodule are no file at the revision; a path below a submodule
// is missing, and so is a path that only starts with its name (#2162).
func TestMemoryFileTellsNoFile(t *testing.T) {
	m, revs := State{Tracked: []string{"a.go", "sub/dir/b.go"}, Submodules: []string{"sub/lib"}}.Memory(t, "/repo")
	for _, name := range []string{"dir", "lib"} {
		if got, err := m.File("/repo/sub", revs.Head, name); got != nil || !errors.Is(err, vcs.ErrNoFile) {
			t.Errorf("File of %s: got %q, %v; want vcs.ErrNoFile", name, got, err)
		}
	}
	for _, name := range []string{"lib/c.go", "li", "di"} {
		if got, err := m.File("/repo/sub", revs.Head, name); got != nil || !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("File of %s: got %q, %v; want fs.ErrNotExist", name, got, err)
		}
	}
}

// answers gives each File question the error of its name; "there" has none.
type answers struct {
	vcs.VCS
	errs map[string]error
}

func (a answers) File(_, _, name string) ([]byte, error) { return nil, a.errs[name] }

// A File row's Check tells vcs.ErrNoFile from each other answer (#2162).
func TestFileCheckTellsNoFile(t *testing.T) {
	v := answers{errs: map[string]error{"dir": vcs.ErrNoFile, "gone": fs.ErrNotExist, "broken": errors.New("failed")}}
	revs := Revs{Head: "c1"}
	if err := (FileRow{Rev: HeadRev, File: "dir", NoFile: true}).Check(v, "/repo", revs); err != nil {
		t.Errorf("Check of a right answer: %v", err)
	}
	for _, r := range []FileRow{
		{Name: "no file, not empty", File: "dir"},
		{Name: "no file, not missing", File: "dir", Missing: true},
		{Name: "no file, not failed", File: "dir", Fails: true},
		{Name: "missing, not no file", File: "gone", NoFile: true},
		{Name: "failed, not no file", File: "broken", NoFile: true},
		{Name: "there, not no file", File: "there", NoFile: true},
	} {
		r.Rev = HeadRev
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
}
