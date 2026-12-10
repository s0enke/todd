package cycle

import (
	"errors"
	"fmt"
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
	names, _ := changedNames(root, string(r), "--relative")
	return NotIgnored(root, names)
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

// ChangedLines are the lines of file that content changes against the file
// at b (the hook's base, the last green, Q86), or nil for all lines when b
// has no such file.
func ChangedLines(root string, b Base, file string, content string) (map[int]bool, string) {
	head, err := b.File(root, file)
	if err != nil {
		return nil, ""
	}
	_, added := lineDiff(string(head), content)
	changed := map[int]bool{}
	for i, a := range added {
		if a {
			changed[i+1] = true
		}
	}
	return changed, ""
}

// diffOf is git's --unified=0 diff of file from head to content.
func diffOf(file string, head, content []byte) (string, string) {
	dir, err := os.MkdirTemp("", "todd-diff-")
	if err != nil {
		return "", "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	defer func() { _ = os.RemoveAll(dir) }()
	a, n := filepath.Join(dir, "head"), filepath.Join(dir, "new")
	// A write into todd's own 0700 temp dir fails only on a full disk. Any
	// mode: the dir is 0700, and a new file writes whatever its mode.
	if err := errors.Join(writeFile(a, head, os.ModePerm), writeFile(n, content, os.ModePerm)); err != nil {
		return "", "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	// Exit 1 means the files differ. In the temp dir: git discovers no
	// repository there, a working dir's may not open (#489).
	diff := exec.Command("git", "diff", "--no-index", "--unified=0", "--no-color", a, n)
	diff.Dir = dir
	out, err := diff.Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return "", "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	return string(out), ""
}

// diffLines is the changed lines in diff, a --unified=0 diff of file: its
// hunks' new lines.
func diffLines(file string, diff string) (map[int]bool, string) {
	changed := map[int]bool{}
	for _, line := range strings.Split(diff, "\n") {
		// Hunk header: @@ -old[,n] +new[,n] @@
		if !strings.HasPrefix(line, "@@ ") {
			continue
		}
		from, n, ok := hunkLines(line)
		if !ok {
			return nil, "todd could not read the diff of " + file + " (" + line + ")"
		}
		for i := range n {
			changed[from+i] = true
		}
	}
	return changed, ""
}

// KeptLines is each line of old that git's diff to new keeps, with its line
// in new (#1194).
func KeptLines(file string, old, new []byte) (map[int]int, string) {
	diff, problem := diffOf(file, old, new)
	if problem != "" {
		return nil, problem
	}
	lines := strings.SplitAfter(string(old), "\n")
	if lines[len(lines)-1] == "" { // after a last newline, or an empty file
		lines = lines[:len(lines)-1]
	}
	return diffKept(file, diff, len(lines))
}

// diffKept is each line of the oldLines old lines that diff, a --unified=0
// diff, keeps, with its line in the new file (#1194): the lines outside its
// hunks, moved by the lines the hunks before them add and remove.
func diffKept(file string, diff string, oldLines int) (map[int]int, string) {
	kept := map[int]int{}
	at, moved := 1, 0 // at: the next old line outside a hunk
	for _, line := range strings.Split(diff, "\n") {
		if !strings.HasPrefix(line, "@@ ") {
			continue
		}
		from, n, ok := hunkOld(line)
		_, added, okNew := hunkLines(line)
		if !ok || !okNew {
			return nil, "todd could not read the diff of " + file + " (" + line + ")"
		}
		end := from // the hunk's first old line
		if n == 0 {
			end = from + 1 // it adds after old line from
		}
		for ; at < end; at++ {
			kept[at] = at + moved
		}
		at, moved = end+n, moved+added-n
	}
	for ; at <= oldLines; at++ {
		kept[at] = at + moved
	}
	return kept, ""
}

// hunkOld is the old lines of hunk header: n from from, read from its
// -old[,n] span; not ok if it does not read.
func hunkOld(header string) (from, n int, ok bool) {
	span := strings.TrimPrefix(strings.Fields(header)[1], "-")
	if _, err := fmt.Sscanf(span, "%d,%d", &from, &n); err == nil {
		return from, n, true
	}
	if _, err := fmt.Sscanf(span, "%d", &from); err == nil {
		return from, 1, true
	}
	return
}

// hunkLines is the new lines of hunk header: n from from, read from its
// +new[,n] span; not ok if it does not read.
func hunkLines(header string) (from, n int, ok bool) {
	span := strings.Fields(header)[2] // "+new[,n]": %d reads the sign
	if _, err := fmt.Sscanf(span, "%d,%d", &from, &n); err == nil {
		return from, n, true
	}
	if _, err := fmt.Sscanf(span, "%d", &from); err != nil {
		return 0, 0, false
	}
	return from, 1, true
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

// writeFile writes the two files ChangedLines diffs: a test swaps it for
// a write that fails.
var writeFile = os.WriteFile
