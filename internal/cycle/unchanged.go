package cycle

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// CodeUnchangedSince: the tree changes files since base, and each is a code
// file that keeps its shape (Q85). Any other file may change a test (go.mod,
// testdata, an embedded file), and so may a code file that is on one side
// only (deleted or new) or that a side cannot read, whatever its shape
// (#1713): then the checkpoint runs as before.
func CodeUnchangedSince(vcs vcs.VCS, l lang.Language, root, base string) bool {
	// Both names of a rename: a file moved away is a delete, on one side only.
	changed, err := vcs.Changed(root, base)
	if err != nil || len(changed) == 0 { // a list with a gap may lack new code (#2161)
		return false
	}
	for _, name := range changed {
		f := filepath.FromSlash(name)
		if l.Classify(f) == lang.Other || Unbuilt(l, f) {
			return false
		}
		now, nowErr := os.ReadFile(filepath.Join(root, f)) // deleted: fs.ErrNotExist
		head, headErr := Rev(base).File(vcs, root, name)   // new: fs.ErrNotExist
		if errors.Join(nowErr, headErr) != nil || !SameCode(l, head, now) {
			return false
		}
	}
	return true
}

// SameCode: old and new are the same code, as the adapter's shape sees it
// (Q85): the same skeleton, imports and function bodies, line numbers
// aside. No test can change, so nothing runs. A new file (no old), or a
// version that does not parse, has no shape to compare.
func SameCode(l lang.Language, old, new []byte) bool {
	was, err1 := l.Shape(old)
	is, err2 := l.Shape(new)
	if errors.Join(err1, err2) != nil || was.Skeleton != is.Skeleton || was.Imports != is.Imports || len(was.Funcs) != len(is.Funcs) {
		return false
	}
	for k, f := range was.Funcs {
		if is.Funcs[k].Body != f.Body {
			return false
		}
	}
	return true
}

// Unbuilt: l's toolchain builds no file at path (lang.Unbuilt): data a
// test may read, comments included, so never code-unchanged (Q85).
func Unbuilt(l lang.Language, path string) bool {
	u, ok := l.(lang.Unbuilt)
	return ok && u.Unbuilt(path)
}

// CodeUnchangedBy says an edit of file, relative to root, to content
// changes no code (Q85): the file keeps its shape and is built (lang.Unbuilt).
func CodeUnchangedBy(l lang.Language, root, file, content string) bool {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: none
	return !Unbuilt(l, file) && SameCode(l, old, []byte(content))
}
