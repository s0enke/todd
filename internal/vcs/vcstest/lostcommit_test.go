package vcstest

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/s0enke/todd/internal/vcs"
)

// ends is a port whose File gives err.
type ends struct {
	vcs.VCS
	err error
}

func (e ends) File(_, _, _ string) ([]byte, error) { return nil, e.err }

// A File row's Check tells vcs.ErrNoCommit from each other answer (#2162).
func TestFileCheckTellsALostCommit(t *testing.T) {
	failed := errors.New("failed")
	for _, tc := range []struct {
		name  string
		row   FileRow
		err   error
		right bool
	}{
		{"lost", FileRow{Lost: true}, vcs.ErrNoCommit, true},
		{"lost, not empty", FileRow{}, vcs.ErrNoCommit, false},
		{"lost, not missing", FileRow{Missing: true}, vcs.ErrNoCommit, false},
		{"lost, not no file", FileRow{NoFile: true}, vcs.ErrNoCommit, false},
		{"lost, not failed", FileRow{Fails: true}, vcs.ErrNoCommit, false},
		{"missing, not lost", FileRow{Lost: true}, fs.ErrNotExist, false},
		{"no file, not lost", FileRow{Lost: true}, vcs.ErrNoFile, false},
		{"failed, not lost", FileRow{Lost: true}, failed, false},
		{"there, not lost", FileRow{Lost: true}, nil, false},
	} {
		if err := tc.row.Check(ends{err: tc.err}, "/repo", Revs{}); (err == nil) != tc.right {
			t.Errorf("%s: Check gives %v, want a right answer: %v", tc.name, err, tc.right)
		}
	}
}
