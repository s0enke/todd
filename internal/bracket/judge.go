package bracket

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/vcs"
)

// Green is the last green tree a call is judged against (todd's record):
// a file's content there, and the files on disk now that differ from it.
type Green interface {
	File(root, file string) ([]byte, error)
	FileBy(v vcs.VCS, root, file string) ([]byte, error)
	ChangedBy(v vcs.VCS, root string) []string
}

// Judge says what becomes of call c, compared in root: "" keeps it, else
// the reason its code changes go back. A call that changed no code or
// moved a ref stays. Code changed on a tree that was last's before the
// call stays too, unjudged for now (#1468). Any other goes back, also one
// with no last green (last nil), and one todd can't judge (a todd-error).
// code says what is code; before reads a file of the tree before the call.
func Judge(vcs vcs.VCS, c vcs.Call, last Green, root string, code func(path string) bool, before func(path string) ([]byte, error)) string {
	switch {
	case len(c.Changes) == 0 || c.RefsMoved:
		return ""
	case last == nil:
		return "bash-put-back: " + putBack(c, "no last green yet: make the first green step with Edit/Write")
	}
	green, err := greenBefore(vcs, c, last, root, code, before)
	switch {
	case err != nil:
		return "todd-error: " + putBack(c, "todd could not tell whether the tree was green ("+err.Error()+")")
	case green:
		return ""
	}
	return "bash-put-back: " + putBack(c, "code changes on a tree that isn't green go through Edit/Write, so each step is judged")
}

// JudgeTree is Judge with check judging code changed on a tree that was
// last's before the call (#1469): the tree after against the tree before,
// as a checkpoint does. Its cause "" keeps the call; any other puts it
// back with the check's reason, or the bracket's own when the tests end
// red or amber. A check that fails puts it back as a todd-error. A call
// after which no code file differs from last stays unchecked: that tree
// was judged green already (#1493).
func JudgeTree(vcs vcs.VCS, c vcs.Call, last Green, root string, code func(path string) bool, before func(path string) ([]byte, error), check func(before, after string) (cause, reason string, err error)) string {
	if backToLastGreen(vcs, c, last, root, code) {
		return ""
	}
	if verdict := Judge(vcs, c, last, root, code, before); verdict != "" || len(c.Changes) == 0 || c.RefsMoved {
		return verdict
	}
	cause, reason, err := check(c.Before, c.After)
	switch {
	case err != nil:
		return "todd-error: " + putBack(c, "todd could not check the tree after the call ("+err.Error()+")")
	case cause == "":
		return ""
	case strings.HasPrefix(cause, "red") || strings.HasPrefix(cause, "amber"):
		return "bash-put-back: " + putBack(c, "new tests and steps that leave tests failing go through Edit/Write, so each step is judged")
	}
	return "bash-put-back: " + putBack(c, cause+": "+reason)
}

// JudgeCall is JudgeTree with write judging a call that adds or changes
// exactly one code file (#1545), as a Write of it, on any tree: its answer
// is write's. A call that moved a ref or is back at last stays unjudged.
func JudgeCall(vcs vcs.VCS, c vcs.Call, last Green, root string, code func(path string) bool, before func(path string) ([]byte, error), write func(vcs.Change) string, check func(before, after string) (cause, reason string, err error)) string {
	ch, ok := c.Write()
	switch {
	case !ok:
		return JudgeTree(vcs, c, last, root, code, before, check) // keeps those calls itself
	case c.RefsMoved || backToLastGreen(vcs, c, last, root, code):
		return ""
	}
	return write(ch)
}

// backToLastGreen says whether no code file differs from last after call
// c (#1493): every path it changed is on disk as last holds it, a deleted
// one missing on both, and no other code file differs.
func backToLastGreen(v vcs.VCS, c vcs.Call, last Green, root string, code func(path string) bool) bool {
	back := last != nil
	if back {
		for _, path := range last.ChangedBy(v, root) {
			back = back && !code(path)
		}
		for _, ch := range c.Changes { // deleted, gone from disk and missing in last, or a regular file read as last holds it: ChangedBy hides what .toddignore lists
			green, err := last.FileBy(v, root, ch.Path)
			path := filepath.Join(root, filepath.FromSlash(ch.Path))
			info, statErr := os.Lstat(path) // no link followed, no FIFO read
			if ch.Status == vcs.Deleted {
				back = back && errors.Is(err, fs.ErrNotExist) && errors.Is(statErr, fs.ErrNotExist)
				continue
			}
			if back = back && err == nil && statErr == nil && info.Mode().IsRegular(); back {
				now, nowErr := os.ReadFile(path)
				back = nowErr == nil && bytes.Equal(green, now)
			}
		}
	}
	return back
}

// greenBefore says whether no code file differed from last before call c.
// A file the call did not change is on disk now as it was; one it changed
// is read from the tree before. A file missing on one side reads as empty,
// as the record counts it; any other failed read is an error.
func greenBefore(vcs vcs.VCS, c vcs.Call, last Green, root string, code func(string) bool, before func(string) ([]byte, error)) (bool, error) {
	called := map[string]bool{}
	for _, ch := range c.Changes {
		called[ch.Path] = true
		was, wasErr := before(ch.Path)
		green, greenErr := last.FileBy(vcs, root, ch.Path)
		if err := errors.Join(unlessMissing(wasErr), unlessMissing(greenErr)); err != nil {
			return false, err
		}
		if !bytes.Equal(was, green) {
			return false, nil
		}
	}
	for _, path := range last.ChangedBy(vcs, root) {
		if code(path) && !called[path] {
			return false, nil
		}
	}
	return true, nil
}

// unlessMissing is err, nil when it says a file is missing.
func unlessMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// putBack is the reason c's code changes went back: their paths, and why.
func putBack(c vcs.Call, why string) string {
	var paths []string
	for _, ch := range c.Changes {
		paths = append(paths, ch.Path)
	}
	return strings.Join(paths, ", ") + " put back: " + why
}
