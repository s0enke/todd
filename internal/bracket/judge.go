package bracket

import (
	"bytes"
	"strings"
)

// Green is the last green tree a call is judged against (todd's record):
// a file's content there, and the files on disk now that differ from it.
type Green interface {
	File(root, file string) ([]byte, error)
	Changed(root string) []string
}

// Judge says what becomes of call c, compared in root: "" keeps it, else
// the reason its code changes go back. A call that changed no code or
// moved a ref stays. Code changed on a tree that was last's before the
// call stays too, unjudged for now (#1468). Any other goes back, also one
// with no last green (last nil). code says what is code; before reads a
// file of the tree before the call.
func Judge(c Call, last Green, root string, code func(path string) bool, before func(path string) ([]byte, error)) string {
	switch {
	case len(c.Changes) == 0 || c.RefsMoved:
		return ""
	case last == nil:
		return putBack(c, "no last green yet: make the first green step with Edit/Write")
	case greenBefore(c, last, root, code, before):
		return ""
	}
	return putBack(c, "code changes on a tree that isn't green go through Edit/Write, so each step is judged")
}

// greenBefore says whether no code file differed from last before call c.
// A file the call did not change is on disk now as it was; one it changed
// is read from the tree before. A file missing on one side reads as empty,
// as the record counts it.
func greenBefore(c Call, last Green, root string, code func(string) bool, before func(string) ([]byte, error)) bool {
	called := map[string]bool{}
	for _, ch := range c.Changes {
		called[ch.Path] = true
		was, _ := before(ch.Path)
		green, _ := last.File(root, ch.Path)
		if !bytes.Equal(was, green) {
			return false
		}
	}
	for _, path := range last.Changed(root) {
		if code(path) && !called[path] {
			return false
		}
	}
	return true
}

// putBack is the reason c's code changes went back: their paths, and why.
func putBack(c Call, why string) string {
	var paths []string
	for _, ch := range c.Changes {
		paths = append(paths, ch.Path)
	}
	return strings.Join(paths, ", ") + " put back: " + why
}
