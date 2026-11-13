package cycle

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// CodeUnchangedSinceHead: the tree changes files since HEAD, and each is a
// code file that keeps its shape (Q85). Any other file may change a test
// (go.mod, testdata, an embedded file), and a deleted or new code file has
// no shape on one side: then the checkpoint runs as before.
func CodeUnchangedSinceHead(l lang.Language, root string) bool {
	base := "HEAD"
	var names []byte
	for _, args := range [][]string{
		{"diff", "--name-only", "--relative", "--no-renames", "-z", base}, // a file moved away is deleted
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		out, _ := git.Output() // no git or no HEAD: nothing changed
		names = append(names, out...)
	}
	changed := strings.FieldsFunc(string(names), func(r rune) bool { return r == 0 })
	if len(changed) == 0 {
		return false
	}
	for _, name := range changed {
		f := filepath.FromSlash(name)
		if l.Classify(f) == lang.Other || Unbuilt(l, f) {
			return false
		}
		now, _ := os.ReadFile(filepath.Join(root, f))       // deleted: none
		show := exec.Command("git", "show", base+":./"+name) // from root, not the repo's top
		show.Dir = root
		head, _ := show.Output() // a new file: none
		if !SameCode(l, head, now) {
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
