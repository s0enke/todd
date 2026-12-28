package base

import (
	"errors"
	"io/fs"

	"github.com/s0enke/todd/internal/vcs"
)

// Unread is the problem of a read of file at the last green that ended in
// err; "" for no error, and for one that is an answer: the last green has no
// such file, its content is nowhere, or its commit is gone (#2162).
func Unread(file string, err error) string {
	for _, answer := range []error{nil, fs.ErrNotExist, ErrNoContent, vcs.ErrNoFile, vcs.ErrNoCommit} {
		if errors.Is(err, answer) {
			return ""
		}
	}
	return CouldNotRead(file, err)
}

// CouldNotRead is the problem of a read of file at the last green that ended
// in err, for a caller to whom no error is an answer.
func CouldNotRead(file string, err error) string {
	return "git could not read " + file + " at the last green (" + err.Error() + "): run the same step again"
}
