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
// ones it does not ignore; without git: none; without r: only the new ones.
func (r Rev) Changed(root string) []string {
	var out []byte
	for _, args := range [][]string{
		{"diff", "--name-only", "--relative", "-z", string(r)},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		names, _ := git.Output()
		out = append(out, names...)
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 })
}

// headFile is file as it is at base, a git tree-ish, in root.
func headFile(root, base, file string) ([]byte, error) {
	return Rev(base).File(root, file)
}

// Heads are the versions at base in root of files (path -> content), and
// the files base lacks, in path order (#361).
func Heads(root, base string, files map[string]string) (map[string]string, []string) {
	return heads(root, Rev(base), files)
}

func heads(root string, b Base, files map[string]string) (map[string]string, []string) {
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
// at base (the hook's base, HEAD, counts as green, Q57), or nil for all
// lines when base has no such file.
func ChangedLines(root string, base string, file string, content string) (map[int]bool, string) {
	return changedLines(root, Rev(base), file, content)
}

func changedLines(root string, b Base, file string, content string) (map[int]bool, string) {
	head, err := b.File(root, file)
	if err != nil {
		return nil, ""
	}
	dir, err := os.MkdirTemp("", "todd-diff-")
	if err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	defer func() { _ = os.RemoveAll(dir) }()
	a, n := filepath.Join(dir, "head"), filepath.Join(dir, "new")
	// A write into todd's own 0700 temp dir fails only on a full disk. Any
	// mode: the dir is 0700, and a new file writes whatever its mode.
	if err := errors.Join(writeFile(a, head, os.ModePerm), writeFile(n, []byte(content), os.ModePerm)); err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	// Exit 1 means the files differ. In the temp dir: git discovers no
	// repository there, a working dir's may not open (#489).
	diff := exec.Command("git", "diff", "--no-index", "--unified=0", "--no-color", a, n)
	diff.Dir = dir
	out, err := diff.Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	return diffLines(file, string(out))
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

// CodeClean says the code files of root are base's, with no new code file
// that is not ignored: other files (docs, notes, config) may differ (#294).
// Without git or a base it is not clean.
func CodeClean(l lang.Language, root, base string) bool {
	var out []byte
	for _, args := range [][]string{
		{"diff", "--name-only", "-z", base},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		names, err := git.Output()
		if err != nil {
			return false
		}
		out = append(out, names...)
	}
	for _, name := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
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
	return changedFiles(l, root, Rev(base), kind)
}

func changedFiles(l lang.Language, root string, b Base, kind lang.Kind) map[string]string {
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

// ChangedProduction maps each production file that differs from base or is
// new and not ignored (as on disk; without git: none; without a base: only
// the new ones) to its content, and file to the new content.
func ChangedProduction(l lang.Language, root string, base string, file string, content string) map[string]string {
	return ChangedProductionSince(l, root, Rev(base), file, content)
}

// ChangedProductionSince is ChangedProduction against b.
func ChangedProductionSince(l lang.Language, root string, b Base, file string, content string) map[string]string {
	files := changedFiles(l, root, b, lang.Production)
	files[filepath.Clean(file)] = content
	return files
}

// writeFile writes the two files ChangedLines diffs: a test swaps it for
// a write that fails.
var writeFile = os.WriteFile
