package vcstest

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// The in-memory adapter gives each File row git's answer (#1669).
func TestFileContract(t *testing.T) {
	for _, r := range FileRows {
		t.Run(r.Name, func(t *testing.T) {
			m, revs := r.State.Memory(t, "/repo")
			if err := r.Check(m, "/repo", revs); err != nil {
				t.Error(err)
			}
		})
	}
}

// fileAt answers File with its content, keyed "root@rev:name"; the name
// a.gone is missing, any other fails. It is asked no other question.
type fileAt struct {
	vcs.VCS
	at map[string]string
}

func (f fileAt) File(root, rev, name string) ([]byte, error) {
	if c, ok := f.at[root+"@"+rev+":"+name]; ok {
		return []byte(c), nil
	}
	if name == "a.gone" {
		return nil, fs.ErrNotExist
	}
	return nil, errors.New("failed")
}

// A File row's Check asks the row's root, rev and name and tells an answer
// that is not the row's: another content, a missing file, or a failure,
// each taken for another; and revs without an id of its rev (#1669).
func TestFileCheckTellsAWrongAnswer(t *testing.T) {
	v := fileAt{at: map[string]string{"/repo/sub@c1:a.go": "x\n", "/repo/sub@c1:e.go": "", "/repo/sub@:a.go": "x\n"}}
	revs := Revs{Head: "c1", Earlier: "c0"}
	for _, r := range []FileRow{
		{Name: "right", Root: "sub", Rev: HeadRev, File: "a.go", Want: "x\n"},
		{Name: "right, missing", Root: "sub", Rev: HeadRev, File: "a.gone", Missing: true},
		{Name: "right, failed", Root: "sub", Rev: NoRev, File: "a.go", Fails: true},
		{Name: "right, the index", Root: "sub", Index: true, File: "a.go", Want: "x\n"},
	} {
		if err := r.Check(v, "/repo", revs); err != nil {
			t.Errorf("Check of a right answer (%s): %v", r.Name, err)
		}
	}
	for _, r := range []FileRow{
		{Name: "another content", Root: "sub", Rev: HeadRev, File: "a.go", Want: "y\n"},
		{Name: "another root", Rev: HeadRev, File: "a.go", Want: "x\n"},
		{Name: "another commit", Root: "sub", Rev: EarlierRev, File: "a.go", Want: "x\n"},
		{Name: "missing, not empty", Root: "sub", Rev: HeadRev, File: "a.gone"},
		{Name: "failed, not empty", Root: "sub", Rev: HeadRev, File: "b.go"},
		{Name: "failed, not missing", Root: "sub", Rev: HeadRev, File: "b.go", Missing: true},
		{Name: "missing, not failed", Root: "sub", Rev: HeadRev, File: "a.gone", Fails: true},
		{Name: "there, not missing", Root: "sub", Rev: HeadRev, File: "e.go", Missing: true},
		{Name: "there, not failed", Root: "sub", Rev: HeadRev, File: "e.go", Fails: true},
	} {
		if err := r.Check(v, "/repo", revs); err == nil {
			t.Errorf("Check of a wrong answer (%s): no error", r.Name)
		}
	}
	if err := (FileRow{Name: "no id", Root: "sub", Rev: HeadRev, File: "a.go", Want: "x\n"}).Check(v, "/repo", Revs{}); err == nil {
		t.Error("Check with no id of the row's rev: no error")
	}
}
