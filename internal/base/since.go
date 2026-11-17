package base

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/cycle"
)

// Since is the base a check of the project at root finds its changes
// against: its record, or rev, a git tree-ish, without one.
func Since(root, rev string) cycle.Base {
	if r, ok := Load(root); ok {
		return r
	}
	return cycle.Rev(rev)
}

// File is file's content at the last green; an error if it was no
// production file there.
func (r Record) File(_, file string) ([]byte, error) {
	content, ok := r.Contents[r.Files[filepath.ToSlash(file)]]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return []byte(content), nil
}

// Changed are the files whose content differs from the record's: git's
// tracked files and the untracked ones it does not ignore, and the
// record's that are gone (read as empty: an empty file holds no code).
func (r Record) Changed(root string) []string {
	ls := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	ls.Dir = root
	out, _ := ls.Output() // without git: only the record's files
	names := maps.Clone(r.Files)
	for _, name := range strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }) {
		names[name] = ""
	}
	var changed []string
	for _, name := range slices.Sorted(maps.Keys(names)) {
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != r.Files[name] {
			changed = append(changed, name)
		}
	}
	return changed
}
