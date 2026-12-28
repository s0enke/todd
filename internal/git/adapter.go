package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/s0enke/todd/internal/vcs"
)

// Adapter is the Git adapter as one value: its methods answer the VCS
// port's questions (internal/vcs) with git. The Configurator builds it
// and gives it to the core.
type Adapter struct{}

// Head is the commit of the HEAD of the repo that holds root; "" without a
// commit or a repo.
func (Adapter) Head(root string) string {
	return output(root, "rev-parse", "-q", "--verify", "HEAD")
}

// Blobs are the blobs at rev of names, relative to root (path -> content),
// from one git cat-file --batch; a name git has no blob of is not in it,
// nor is one with a newline, which the batch can't ask for. None without
// rev or git, or when git fails.
func (Adapter) Blobs(root, rev string, names []string) map[string]string {
	at := map[string]string{}
	var in strings.Builder
	var asked []string
	for _, n := range names {
		if rev != "" && !strings.Contains(n, "\n") {
			asked = append(asked, n)
			in.WriteString(rev + ":./" + n + "\n")
		}
	}
	cmd := command(root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(in.String())
	out, err := cmd.Output()
	if err != nil {
		return at // a failed batch: what came may be cut short (roborev 2083)
	}
	for n, b := range batchOut(out, asked) {
		at[n] = b
	}
	return at
}

// File is name, relative to root, as show gives it at rev. When show fails,
// git ls-tree says what rev has at name. It lists nothing: the error is
// fs.ErrNotExist. It lists an object that is no blob, a dir (tree) or a
// submodule (commit): the error is vcs.ErrNoFile. When git ls-tree fails too
// and rev is a commit that the repo lacks (lost): vcs.ErrNoCommit with show's
// error. Else the error is show's. A "/" at the end of name, as Files gives
// it for a repo in the repo, is left out: with it, git ls-tree lists what is
// in the dir.
func (Adapter) File(root, rev, name string) ([]byte, error) {
	name = strings.TrimSuffix(filepath.ToSlash(name), "/")
	content, err := show(rev, name, root)
	if err != nil {
		listed, lsErr := command(root, "ls-tree", "-z", rev, "--", "./"+name).Output()
		if lsErr != nil {
			if rev != "" && lost(root, rev) {
				return nil, fmt.Errorf("%w: %w", vcs.ErrNoCommit, err)
			}
			return nil, err
		}
		if len(listed) == 0 {
			return nil, os.ErrNotExist
		}
		if strings.Fields(string(listed))[1] != "blob" { // "<mode> <type> <id>\t<path>"
			return nil, vcs.ErrNoFile
		}
	}
	return content, err
}

// lost says that the repo at root has no commit rev: git cat-file
// --batch-check answers "missing" for it. A broken object or no repo gives no
// answer. An object file that git may not open is "missing" to git too.
func lost(root, rev string) bool {
	cmd := command(root, "cat-file", "--batch-check")
	cmd.Stdin = strings.NewReader(rev + "^{commit}\n")
	answer, _ := cmd.Output() // git failed: no answer
	return string(answer) == rev+"^{commit} missing\n"
}

// Changed are the files under root that git's diff against rev names, and
// the untracked ones it does not ignore, relative to root; a rename is
// both names. The error is of the first git command that failed, with git's
// message; the names of a failed command are left out.
func (Adapter) Changed(root, rev string) ([]string, error) {
	return listNames(root, rev, "--relative", "--no-renames")
}

// ChangedInRepo are the files of the whole repo that git's diff against
// rev names, by path from the repo top, a rename by its new name only, and
// the untracked ones under root it does not ignore, relative to root.
// False when a git command failed: its names are left out.
func (Adapter) ChangedInRepo(root, rev string) ([]string, bool) {
	return changedNames(root, rev)
}

// UpstreamBase is the merge base of the HEAD of the repo that holds root
// with its upstream; "" without a repo, an upstream or a merge base.
func (Adapter) UpstreamBase(root string) string {
	return output(root, "merge-base", "HEAD", "@{upstream}")
}

// Delivered are the files, named from root, that git changed between the
// commits from and to whose content on disk is to's blob, by git's object
// ids (#1254). One gone from both counts too, and a rename is both names.
// None without a repo or either commit. Git runs once for the diff and
// once to hash the files on disk.
func (Adapter) Delivered(root, from, to string) []string {
	raw := strings.FieldsFunc(output(root, "diff", "--raw", "--no-abbrev", "--no-renames", "--relative", "-z", from, to), func(c rune) bool { return c == 0 })
	blob := map[string]string{} // the new base's blob of a path; none when it is gone there
	var names, on []string
	for i := 0; i < len(raw); i += 2 {
		name, id := raw[i+1], strings.Fields(raw[i])[3]
		names = append(names, name)
		if strings.Trim(id, "0") != "" {
			blob[name] = id
		}
		if info, err := os.Stat(filepath.Join(root, name)); err == nil && info.Mode().IsRegular() { // git hashes no directory (a submodule), and fails on all
			on = append(on, name)
		}
	}
	disk := map[string]string{}
	for i, id := range strings.Fields(output(root, append([]string{"hash-object", "--"}, on...)...)) {
		disk[on[i]] = id
	}
	var files []string
	for _, name := range names {
		if blob[name] == disk[name] {
			files = append(files, name)
		}
	}
	return files
}

// Files are the files of root that git tracks or does not ignore,
// relative to root, from git ls-files -z; false outside a repo, where git
// fails.
func (Adapter) Files(root string) ([]string, bool) {
	out, err := lsFiles(root)
	if err != nil {
		return nil, false
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), true
}

// IgnoredBy are the files under root that patterns, in .gitignore syntax,
// match, as ignoredBy matches an exclude file: the adapter writes patterns
// to a temp file for git to read (#1085). No temp file: none.
func (Adapter) IgnoredBy(root, patterns string) map[string]bool {
	f, err := os.CreateTemp("", "todd-patterns-")
	if err != nil {
		return nil
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, _ = f.WriteString(patterns)
	_ = f.Close()
	name, _ := filepath.Abs(f.Name()) // the temp file exists: its path resolves
	return ignoredBy(root, name)
}
