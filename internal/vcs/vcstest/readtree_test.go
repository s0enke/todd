package vcstest

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter writes each ReadTree row's tree as git does (#978).
func TestReadTreeContract(t *testing.T) {
	for _, r := range ReadTreeRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// writesAt writes its files of "root@tree" into the dir and gives the dir
// below it; any other tree fails with msg. It is asked no other question.
type writesAt struct {
	vcs.VCS
	files map[string]map[string]string
	below string
	msg   string
}

func (w writesAt) ReadTree(root, tree, dir string) (string, error) {
	files, ok := w.files[root+"@"+tree]
	if !ok {
		return "", errors.New(w.msg)
	}
	return filepath.Join(dir, w.below), write(dir, files)
}

// A ReadTree row's Check asks the row's root and tree, removes the dir, and
// tells files that are not the row's, another dir than root's, a failure
// that is not the row's or has no trimmed message, no dir to write to, and
// revs without an id of its commit (#978).
func TestReadTreeCheckTellsAWrongAnswer(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	files := map[string]string{"a.go": "x\n", "sub/b.go": "y\n"}
	v := writesAt{files: map[string]map[string]string{"/repo/sub@c1": files, "/repo/sub@": files, "/repo@c1": files}, below: "sub", msg: "no tree"}
	revs := Revs{Head: "c1", Earlier: "c0"}
	right := ReadTreeRow{Root: "sub", Tree: HeadRev, Want: files}
	fails := ReadTreeRow{Root: "sub", Tree: NoRev, Fails: true}
	for _, r := range []ReadTreeRow{right, fails} {
		if err := r.Check(v, "/repo", revs); err != nil {
			t.Errorf("Check of a right answer (%+v): %v", r, err)
		}
	}
	for name, r := range map[string]ReadTreeRow{
		"a file fewer":     {Root: "sub", Tree: HeadRev, Want: map[string]string{"a.go": "x\n"}},
		"no failure":       {Root: "sub", Tree: HeadRev, Want: files, Fails: true},
		"another dir":      {Tree: HeadRev, Want: files},
		"an extra failure": {Root: "sub", Tree: EarlierRev, Want: files},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", name)
		}
	}
	if left, _ := os.ReadDir(os.TempDir()); len(left) != 0 {
		t.Errorf("Check leaves %d dirs", len(left))
	}
	if err := right.Check(v, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's commit: no error")
	}
	v.msg = "no tree\n"
	if err := fails.Check(v, "/repo", revs); err == nil {
		t.Error("Check of a failure whose message is not trimmed: no error")
	}
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "gone"))
	if err := fails.Check(v, "/repo", revs); err == nil || err.Error() == "no tree" {
		t.Errorf("Check with no dir to write to: %v, want the error of the dir", err)
	}
}
