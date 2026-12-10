package cycle

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/toddignore"
)

// Base is the tree the cycle's changes are found against (#558): a git
// tree-ish (Rev) or the last green's record.
type Base interface {
	// File is file, relative to root, as it is at the base; an error if
	// the base has no such file.
	File(root, file string) ([]byte, error)
	// Changed are the files under root that differ from the base or are
	// new and not ignored, slash-separated and relative to root.
	Changed(root string) []string
}

// Rev is a git tree-ish in root's repository as a base: HEAD, or a
// checkpoint's base commit.
type Rev string

// File is file as git shows it at r. "./" reads file from root, which may
// be a subdir of the repo.
func (r Rev) File(root, file string) ([]byte, error) {
	show := exec.Command("git", "show", string(r)+":./"+filepath.ToSlash(file))
	show.Dir = root
	return show.Output()
}

// Changed are the files git's diff against r names, and the untracked
// ones it does not ignore, .toddignore's left out (#1082); without git:
// none; without r: only the new ones.
func (r Rev) Changed(root string) []string {
	names, _ := r.Listed(root)
	return names
}

// Listed is Changed and whether git could list them all.
func (r Rev) Listed(root string) (names []string, ok bool) {
	names, ok = changedNames(root, string(r), "--relative", "--no-renames") // a rename's old path too (roborev 489)
	return NotIgnored(root, names), ok
}

// NotIgnored drops from names the files root's .toddignore lists (Q78), so a
// file it excludes is neither a change nor recorded (#1082). It reads the
// list once.
func NotIgnored(root string, names []string) []string {
	ignored := toddignore.Listed(root)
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
func Heads(root string, b Base, files map[string]string) (map[string]string, []string) {
	heads := map[string]string{}
	var added []string
	for _, f := range slices.Sorted(maps.Keys(files)) {
		if head, err := b.File(root, f); err == nil {
			heads[f] = string(head)
		} else {
			added = append(added, f)
		}
	}
	return heads, added
}

// ChangedLines is Changed, with a problem that is always empty since the
// line diff runs in process (#555, c116469).
func ChangedLines(root string, b Base, file string, content string) (map[int]bool, string) {
	return Changed(root, b, file, content), ""
}

// Changed are the lines of file that content changes against the file at b
// (the hook's base, the last green, Q86), or nil for all lines when b has
// no such file.
func Changed(root string, b Base, file string, content string) map[int]bool {
	head, err := b.File(root, file)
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

// KeptLines is Kept, with a problem that is always empty since the line
// diff runs in process (#555, c116469).
func KeptLines(file string, old, new []byte) (map[int]int, string) {
	return Kept(old, new), ""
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

// changedNames are the files git's diff against rev names (with diffOpts),
// and the untracked ones it does not ignore, slash-separated and relative to
// root; ok is false when a git command failed, and its names are left out.
func changedNames(root, rev string, diffOpts ...string) (names []string, ok bool) {
	ok = true
	var out []byte
	for _, args := range [][]string{
		append(append([]string{"diff", "--name-only", "-z"}, diffOpts...), rev),
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		if b, err := git.Output(); err == nil {
			out = append(out, b...)
		} else {
			ok = false
		}
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), ok
}

// CodeClean says the code files of root are base's, with no new code file
// that is not ignored: other files (docs, notes, config) may differ (#294).
// Without git or a base it is not clean.
func CodeClean(l lang.Language, root, base string) bool {
	names, ok := changedNames(root, base)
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
func ChangedFiles(l lang.Language, root, base string, kind lang.Kind) map[string]string {
	return ChangedSince(l, root, Rev(base), kind)
}

// ChangedSince is ChangedFiles against b: the record of the last green, or
// a Rev.
func ChangedSince(l lang.Language, root string, b Base, kind lang.Kind) map[string]string {
	files := map[string]string{}
	for _, slashed := range b.Changed(root) {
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
func ChangedProduction(l lang.Language, root string, b Base, file string, content string) map[string]string {
	files := ChangedSince(l, root, b, lang.Production)
	files[filepath.Clean(file)] = content
	return files
}
