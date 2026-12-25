package vcstest

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/vcs"
)

// PathsRow is one question about a State that a list of paths answers,
// OffHead or Ignored, and git's answer.
type PathsRow struct {
	Name  string
	State State
	Root  string   // the project root, a slash path from the repo top; "" = the top
	Want  []string // the answer, relative to Root, in path order; nil = none
}

// OffHeadRows are the contract rows of OffHead.
var OffHeadRows = []PathsRow{
	{Name: "nothing changed", State: State{Tracked: []string{"a.go"}}},
	{Name: "edited, gone and new files", State: State{Tracked: []string{"a.go", "b.go", "c.go"}, Untracked: []string{"d.go"}, Disk: map[string]string{"a.go": "new\n"}, Gone: []string{"b.go"}}, Want: []string{"a.go", "b.go"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}, Disk: map[string]string{"a.go": "new\n", "sub/a.go": "new\n"}}, Root: "sub", Want: []string{"a.go"}},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}},
}

// CheckOffHead asks v for the files off HEAD of the project at Root below
// top, the dir of the row's state, and tells an answer that is not Want, in
// any order.
func (r PathsRow) CheckOffHead(v vcs.VCS, top string) error {
	return r.check("OffHead", v.OffHead(filepath.Join(top, filepath.FromSlash(r.Root))))
}

// IgnoredRows are the contract rows of Ignored. An ignored file has a file
// that is not ignored beside it: git also names a dir that holds ignored
// files only, and no row pins that.
var IgnoredRows = []PathsRow{
	{Name: "an ignored file", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}, Ignored: []string{"c.go"}}, Want: []string{"c.go"}},
	{Name: "a dir ignored as a whole", State: State{Tracked: []string{"a.go"}, Ignored: []string{"v/x.go", "v/y.go"}, IgnoredDirs: []string{"v/"}}, Want: []string{"v/"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}, Ignored: []string{"c.go", "sub/c.go", "sub/v/x.go"}, IgnoredDirs: []string{"sub/v/"}}, Root: "sub", Want: []string{"c.go", "v/"}},
	{Name: "no commit", State: State{Tracked: []string{"a.go"}, Ignored: []string{"c.go"}, NoCommit: true}, Want: []string{"c.go"}},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}},
}

// CheckIgnored asks v for the ignored paths of the project at Root below
// top, the dir of the row's state, and tells an answer that is not Want, in
// any order.
func (r PathsRow) CheckIgnored(v vcs.VCS, top string) error {
	return r.check("Ignored", v.Ignored(filepath.Join(top, filepath.FromSlash(r.Root))))
}

// check tells got, question's answer, that is not Want, in any order.
func (r PathsRow) check(question string, got []string) error {
	if got = slices.Sorted(slices.Values(got)); !slices.Equal(got, r.Want) {
		return fmt.Errorf("%s(%q) = %q, want %q", question, r.Root, got, r.Want)
	}
	return nil
}

// KnowsRow is one Knows question about a State and git's answer.
type KnowsRow struct {
	Name    string
	State   State
	Root    string // the project root, a slash path from the repo top; "" = the top
	Rev     Rev    // the commit asked about; NoRev: a rev the repo does not know
	RevName string // the rev asked for by this name, in place of Rev's id; "" = by the id
	Want    bool   // Knows' answer
}

// KnowsRows are the contract rows of Knows.
var KnowsRows = []KnowsRow{
	{Name: "HEAD's commit", State: State{Tracked: []string{"a.go"}}, Rev: HeadRev, Want: true},
	{Name: "HEAD by its name, from below the top", State: State{Tracked: []string{"sub/a.go"}}, Root: "sub", RevName: "HEAD", Want: true},
	{Name: "the earlier commit", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, Want: true},
	{Name: "an unknown rev", State: State{Tracked: []string{"a.go"}}, Rev: NoRev},
	{Name: "a full object id the repo lacks", State: State{Tracked: []string{"a.go"}}, RevName: "0123456789abcdef0123456789abcdef01234567", Want: true},
	{Name: "HEAD by its name, no commit", State: State{Tracked: []string{"a.go"}, NoCommit: true}, RevName: "HEAD"},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, RevName: "HEAD"},
	{Name: "a full object id outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, RevName: "0123456789abcdef0123456789abcdef01234567"},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want, and
// revs without an id of Rev.
func (r KnowsRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev, err := revs.asked(r.Rev, r.RevName)
	if err != nil {
		return err
	}
	if got := v.Knows(filepath.Join(top, filepath.FromSlash(r.Root)), rev); got != r.Want {
		return fmt.Errorf("Knows(%q, %q) = %v, want %v", r.Root, rev, got, r.Want)
	}
	return nil
}

// DiffersRow is one Differs question about a State and git's answer.
type DiffersRow struct {
	Name    string
	State   State
	Root    string // the project root, a slash path from the repo top; "" = the top
	Rev     Rev    // the commit asked about; NoRev: a rev the repo does not know
	RevName string // the rev asked for by this name, in place of Rev's id; "" = by the id
	File    string // the path asked about, relative to Root
	Want    bool   // Differs' answer
}

// DiffersRows are the contract rows of Differs.
var DiffersRows = []DiffersRow{
	{Name: "an unchanged file", State: State{Tracked: []string{"a.go", "b.go"}, Disk: map[string]string{"b.go": "new\n"}}, Rev: HeadRev, File: "a.go"},
	{Name: "a file edited on disk", State: State{Tracked: []string{"a.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: HeadRev, File: "a.go", Want: true},
	{Name: "a file edited on disk, HEAD by its name", State: State{Tracked: []string{"a.go"}, Disk: map[string]string{"a.go": "new\n"}}, RevName: "HEAD", File: "a.go", Want: true},
	{Name: "a file gone on disk", State: State{Tracked: []string{"a.go"}, Gone: []string{"a.go"}}, Rev: HeadRev, File: "a.go", Want: true},
	{Name: "committed since the rev", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, File: "a.go", Want: true},
	{Name: "on disk as at the rev", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}, Disk: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, File: "a.go"},
	{Name: "an untracked file", State: State{Tracked: []string{"a.go"}, Untracked: []string{"b.go"}}, Rev: HeadRev, File: "b.go"},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}, Disk: map[string]string{"sub/a.go": "new\n"}}, Root: "sub", Rev: HeadRev, File: "a.go", Want: true},
	{Name: "an unknown rev", State: State{Tracked: []string{"a.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: NoRev, File: "a.go"},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, RevName: "HEAD", File: "a.go"},
}

// Check asks v the row's question about the project at Root below top,
// the dir of the row's state, and tells an answer that is not Want, and
// revs without an id of Rev.
func (r DiffersRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev, err := revs.asked(r.Rev, r.RevName)
	if err != nil {
		return err
	}
	if got := v.Differs(filepath.Join(top, filepath.FromSlash(r.Root)), rev, r.File); got != r.Want {
		return fmt.Errorf("Differs(%q, %q, %q) = %v, want %v", r.Root, rev, r.File, got, r.Want)
	}
	return nil
}

// ExcludesRow is one Excludes question and git's answer; it is about no
// repository.
type ExcludesRow struct {
	Name     string
	Patterns string
	File     string // the path asked about
	Want     bool   // Excludes' answer
}

// ExcludesRows are the contract rows of Excludes.
var ExcludesRows = []ExcludesRow{
	{Name: "a name", Patterns: "a.go\n", File: "a.go", Want: true},
	{Name: "a name counts at every depth", Patterns: "a.go\n", File: "d/a.go", Want: true},
	{Name: "another name", Patterns: "a.go\n", File: "b.go"},
	{Name: "the end of a name", Patterns: "a.go\n", File: "aa.go"},
	{Name: "a path", Patterns: "d/a.go\n", File: "d/a.go", Want: true},
	{Name: "a path counts from the top only", Patterns: "d/a.go\n", File: "e/d/a.go"},
	{Name: "a dir by its name", Patterns: "d\n", File: "d/a.go", Want: true},
	{Name: "a dir only", Patterns: "d/\n", File: "d/a.go", Want: true},
	{Name: "a dir only, at every depth", Patterns: "d/\n", File: "e/d/a.go", Want: true},
	{Name: "a dir only is no file", Patterns: "d/\n", File: "d"},
	{Name: "a dir by its path", Patterns: "d/e/\n", File: "d/e/a.go", Want: true},
	{Name: "a dir by its path, no slash at the end", Patterns: "d/e\n", File: "d/e/a.go", Want: true},
	{Name: "a dir by its path, from the top only", Patterns: "d/e/\n", File: "x/d/e/a.go"},
	{Name: "no patterns", Patterns: "", File: "a.go"},
	{Name: "a later line, no newline at the end", Patterns: "b.go\n\na.go", File: "a.go", Want: true},
	{Name: "an earlier line", Patterns: "a.go\nb.go\n", File: "a.go", Want: true},
}

// Check asks v the row's question and tells an answer that is not Want.
func (r ExcludesRow) Check(v vcs.VCS) error {
	if got := v.Excludes(r.Patterns, r.File); got != r.Want {
		return fmt.Errorf("Excludes(%q, %q) = %v, want %v", r.Patterns, r.File, got, r.Want)
	}
	return nil
}

// WorktreeRow is one Worktree command about a State and what git makes.
type WorktreeRow struct {
	Name    string
	State   State
	Root    string            // the project root, a slash path from the repo top; "" = the top
	Rev     Rev               // the commit asked for; NoRev: a rev the repo does not know
	RevName string            // the rev asked for by this name, in place of Rev's id; "" = by the id
	Want    map[string]string // the files of Root's dir in the worktree, with their content
	Fails   bool              // Worktree gives an error
}

// WorktreeRows are the contract rows of Worktree.
var WorktreeRows = []WorktreeRow{
	{Name: "HEAD's files, not the disk's", State: State{Tracked: []string{"a.go", "d/b.go"}, Untracked: []string{"c.go"}, Disk: map[string]string{"a.go": "new\n"}}, Rev: HeadRev, Want: map[string]string{"a.go": "a.go\n", "d/b.go": "d/b.go\n"}},
	{Name: "HEAD by its name", State: State{Tracked: []string{"a.go"}, Earlier: map[string]string{"a.go": "a\n"}}, RevName: "HEAD", Want: map[string]string{"a.go": "a.go\n"}},
	{Name: "the earlier commit", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n"}}, Rev: EarlierRev, Want: map[string]string{"a.go": "a\n"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/b.go"}}, Root: "sub", Rev: HeadRev, Want: map[string]string{"b.go": "sub/b.go\n"}},
	{Name: "an unknown rev", State: State{Tracked: []string{"a.go"}}, Rev: NoRev, Fails: true},
	{Name: "outside a repo", State: State{Untracked: []string{"a.go"}, NoRepo: true}, RevName: "HEAD", Fails: true},
}

// Check asks v for the row's worktree of the project at Root below top,
// the dir of the row's state, and removes it. It tells files that are not
// Want, a worktree that stays on disk, a failure that is not the row's or
// has no trimmed message, and revs without an id of Rev.
func (r WorktreeRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev, err := revs.asked(r.Rev, r.RevName)
	if err != nil {
		return err
	}
	dir, remove, err := v.Worktree(filepath.Join(top, filepath.FromSlash(r.Root)), rev)
	if err != nil {
		return failure("Worktree", r.Fails, err)
	}
	got := filesIn(dir)
	remove()
	if r.Fails || !maps.Equal(got, r.Want) {
		return fmt.Errorf("Worktree(%q, %q) holds %q, want %q, fails %v", r.Root, rev, got, r.Want, r.Fails)
	}
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("Worktree(%q, %q): %s stays on disk after remove", r.Root, rev, dir)
	}
	return nil
}

// ReadTreeRow is one ReadTree command about a State, in a worktree of a
// commit, and what git makes of it.
type ReadTreeRow struct {
	Name  string
	State State
	Root  string            // the project root, a slash path from the repo top; "" = the top
	Rev   Rev               // the commit of the worktree
	Tree  Rev               // the commit whose tree is asked for; NoRev: a tree the repo does not know
	Want  map[string]string // the files of Root's dir in the worktree then, with their content
	Fails bool              // ReadTree gives an error
}

// ReadTreeRows are the contract rows of ReadTree.
var ReadTreeRows = []ReadTreeRow{
	{Name: "HEAD's tree in the earlier commit's worktree", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n", "c.go": "c\n"}}, Rev: EarlierRev, Tree: HeadRev, Want: map[string]string{"a.go": "a.go\n", "b.go": "b.go\n"}},
	{Name: "the earlier tree in HEAD's worktree", State: State{Tracked: []string{"a.go", "b.go"}, Earlier: map[string]string{"a.go": "a\n", "c.go": "c\n"}}, Rev: HeadRev, Tree: EarlierRev, Want: map[string]string{"a.go": "a\n", "c.go": "c\n"}},
	{Name: "a root below the repo top", State: State{Tracked: []string{"a.go", "sub/a.go"}, Earlier: map[string]string{"a.go": "a\n", "sub/a.go": "b\n"}}, Root: "sub", Rev: EarlierRev, Tree: HeadRev, Want: map[string]string{"a.go": "sub/a.go\n"}},
	{Name: "an unknown tree", State: State{Tracked: []string{"a.go"}}, Rev: HeadRev, Tree: NoRev, Fails: true},
}

// Check asks v for a worktree of Rev of the project at Root below top, the
// dir of the row's state, gives it the files of Tree, and removes it. It
// tells files that are not Want, a failure that is not the row's or has no
// trimmed message, and revs without an id of Rev or Tree.
func (r ReadTreeRow) Check(v vcs.VCS, top string, revs Revs) error {
	rev, err := revs.asked(r.Rev, "")
	if err != nil {
		return err
	}
	tree, err := revs.asked(r.Tree, "")
	if err != nil {
		return err
	}
	root := filepath.Join(top, filepath.FromSlash(r.Root))
	dir, remove, err := v.Worktree(root, rev)
	if err != nil {
		return err
	}
	defer remove()
	if err := v.ReadTree(root, tree, dir); err != nil {
		return failure("ReadTree", r.Fails, err)
	}
	if got := filesIn(dir); r.Fails || !maps.Equal(got, r.Want) {
		return fmt.Errorf("ReadTree(%q, %q) leaves %q, want %q, fails %v", r.Root, tree, got, r.Want, r.Fails)
	}
	return nil
}

// failure tells err, command's, when the row wants no failure or err's
// message is empty or not trimmed.
func failure(command string, wanted bool, err error) error {
	if msg := err.Error(); !wanted || msg == "" || msg != strings.TrimSpace(msg) {
		return fmt.Errorf("%s fails with %q; want a failure %v, with a trimmed message", command, msg, wanted)
	}
	return nil
}

// filesIn are the files below dir with their content, by slash path from
// it, but git's own.
func filesIn(dir string) map[string]string {
	files := map[string]string{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != ".git" {
			content, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(dir, p)
			files[filepath.ToSlash(rel)] = string(content)
		}
		return err
	})
	return files
}
