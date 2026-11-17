package base

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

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
// production or test file there.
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
	names := maps.Clone(r.Files) // without git: only these
	for _, name := range listed(root) {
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
