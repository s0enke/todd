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

// headFile is file as it is at base, a git tree-ish, in root. "./" reads
// file from root, which may be a subdir of the repo.
func headFile(root, base, file string) ([]byte, error) {
	show := exec.Command("git", "show", base+":./"+filepath.ToSlash(file))
	show.Dir = root
	return show.Output()
}

// Heads are the versions at base in root of files (path -> content), and
// the files base lacks, in path order (#361).
func Heads(root, base string, files map[string]string) (map[string]string, []string) {
	heads := map[string]string{}
	var added []string
	for _, f := range slices.Sorted(maps.Keys(files)) {
		if head, err := headFile(root, base, f); err == nil {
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
	head, err := headFile(root, base, file)
	if err != nil {
		return nil, ""
	}
	dir, err := os.MkdirTemp("", "todd-diff-")
	if err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	defer func() { _ = os.RemoveAll(dir) }()
	a, b := filepath.Join(dir, "head"), filepath.Join(dir, "new")
	// A write into todd's own 0700 temp dir fails only on a full disk; a test
	// would need a fake filesystem to reach it (#556). Any mode: the dir is
	// 0700, and a new file writes whatever its mode.
	if err := errors.Join(writeFile(a, head, os.ModePerm), writeFile(b, []byte(content), os.ModePerm)); err != nil {
		return nil, "todd could not compare " + file + " with HEAD (" + err.Error() + ")"
	}
	// Exit 1 means the files differ. In the temp dir: git discovers no
	// repository there, a working dir's may not open (#489).
	diff := exec.Command("git", "diff", "--no-index", "--unified=0", "--no-color", a, b)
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
	var out []byte
	for _, args := range [][]string{
		{"diff", "--name-only", "--relative", "-z", base},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		names, _ := git.Output()
		out = append(out, names...)
	}
	files := map[string]string{}
	for _, slashed := range strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 }) {
		name := filepath.FromSlash(slashed)
		if l.Classify(name) != kind {
			continue
		}
		if b, err := os.ReadFile(filepath.Join(root, name)); err == nil {
			files[name] = string(b)
		}
	}
	return files
}

// ChangedProduction maps each production file that differs from base or is
// new and not ignored (as on disk; without git: none; without a base: only
// the new ones) to its content, and file to the new content.
func ChangedProduction(l lang.Language, root string, base string, file string, content string) map[string]string {
	files := ChangedFiles(l, root, base, lang.Production)
	files[filepath.Clean(file)] = content
	return files
}

// writeFile writes the two files ChangedLines diffs: a test swaps it for
// a write that fails.
var writeFile = os.WriteFile
