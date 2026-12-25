package cycle

import (
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// VCS is the port until each caller passes its own (interim, #1669).
var VCS vcs.VCS = git.Adapter{}

// Base is the tree the cycle's changes are found against (#558): a git
// tree-ish (Rev) or the last green's record.
type Base interface {
	// File is file, relative to root, as it is at the base; an error if
	// the base has no such file.
	File(root, file string) ([]byte, error)
	// FileBy is File, with v to ask for it (#1669).
	FileBy(v vcs.VCS, root, file string) ([]byte, error)
	// ChangedBy are the files under root that differ from the base or are
	// new and not ignored, slash-separated and relative to root; v says
	// which .toddignore lists (#1666).
	ChangedBy(v vcs.VCS, root string) []string
}

// Rev is a git tree-ish in root's repository as a base: HEAD, or a
// checkpoint's base commit.
type Rev string

// File is file, relative to root, as git.Show gives it at r.
func (r Rev) File(root, file string) ([]byte, error) {
	return r.FileBy(VCS, root, file)
}

func (r Rev) FileBy(vcs vcs.VCS, root string, file string) ([]byte, error) {
	rev := string(r)
	return vcs.File(root, rev, file)
}

// ChangedBy are the files git's diff against r names, and the untracked
// ones it does not ignore, .toddignore's left out by v (#1082, #1666);
// without git: none; without r: only the new ones.
func (r Rev) ChangedBy(v vcs.VCS, root string) []string {
	names, _ := r.Listed(v, root)
	return names
}

// Listed is ChangedBy and whether git could list them all.
func (r Rev) Listed(vcs vcs.VCS, root string) (names []string, ok bool) {
	names, ok = vcs.Changed(root, string(r)) // a rename's old path too (roborev 489)
	return NotIgnored(vcs, root, names), ok
}

// NotIgnored drops from names the files root's .toddignore lists (Q78), so a
// file it excludes is neither a change nor recorded (#1082). It reads the
// list once.
func NotIgnored(vcs vcs.VCS, root string, names []string) []string {
	ignored := toddignore.Listed(vcs, root)
	var kept []string
	for _, n := range names {
		if !ignored[n] {
			kept = append(kept, n)
		}
	}
	return kept
}

// Heads are the versions at b in root of files (path -> content), and the
// files b lacks, in path order (#361).
func Heads(vcs vcs.VCS, root string, b Base, files map[string]string) (map[string]string, []string) {
	heads := map[string]string{}
	var added []string
	for _, f := range slices.Sorted(maps.Keys(files)) {
		if head, err := b.FileBy(vcs, root, f); err == nil {
			heads[f] = string(head)
		} else {
			added = append(added, f)
		}
	}
	return heads, added
}

// ChangedLines are the lines of file that content changes against the file
// at b (the hook's base, the last green, Q86), or nil for all lines when b
// has no such file.
func ChangedLines(vcs vcs.VCS, root string, b Base, file string, content string) map[int]bool {
	head, err := b.FileBy(vcs, root, file)
	if err != nil {
		return nil
	}
	_, added := lineDiff(string(head), content)
	changed := map[int]bool{}
	for i, a := range added {
		if a {
			changed[i+1] = true
		}
	}
	return changed
}

// Kept is each line of old that the line diff to new keeps, with its line
// in new (#1194).
func Kept(old, new []byte) map[int]int {
	removed, added := lineDiff(string(old), string(new))
	kept := map[int]int{}
	n := 0 // lines of new so far
	for i, r := range removed {
		if r {
			continue
		}
		for added[n] { // each kept line of old has one in new
			n++
		}
		n++
		kept[i+1] = n
	}
	return kept
}

// CodeClean says the code files of root are base's, with no new code file
// that is not ignored: other files (docs, notes, config) may differ (#294).
// Without git or a base it is not clean.
func CodeClean(vcs vcs.VCS, l lang.Language, root, base string) bool {
	names, ok := vcs.ChangedInRepo(root, base)
	if !ok {
		return false
	}
	for _, name := range names {
		if l.Classify(name) != lang.Other {
			return false
		}
	}
	return true
}

// ChangedFiles maps each file of this kind that differs from base or is new
// and not ignored (as on disk; without git: none; without a base: only the
// new ones) to its content.
func ChangedFiles(vcs vcs.VCS, l lang.Language, root, base string, kind lang.Kind) map[string]string {
	return ChangedSince(vcs, l, root, Rev(base), kind)
}

// ChangedSince is ChangedFiles against b: the record of the last green, or
// a Rev.
func ChangedSince(vcs vcs.VCS, l lang.Language, root string, b Base, kind lang.Kind) map[string]string {
	files := map[string]string{}
	for _, slashed := range b.ChangedBy(vcs, root) {
		name := filepath.FromSlash(slashed)
		if l.Classify(name) != kind {
			continue
		}
		if content, err := os.ReadFile(filepath.Join(root, name)); err == nil {
			files[name] = string(content)
		}
	}
	return files
}

// ChangedProduction maps each production file that differs from b or is
// new and not ignored (as on disk) to its content, and file to the new
// content.
func ChangedProduction(vcs vcs.VCS, l lang.Language, root string, b Base, file string, content string) map[string]string {
	files := ChangedSince(vcs, l, root, b, lang.Production)
	files[filepath.Clean(file)] = content
	return files
}
