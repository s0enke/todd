package check

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/s0enke/todd/internal/vcs"
)

// treeView is the project's VCS port as a checkpoint of a tree-ish sees it
// (#978). The judged dir holds the tree's files and is in no repo, so the
// view answers for it from the project's repo, as if the dir were a checkout
// whose one commit is the base: each revision asked for there is the base.
// Any other root, and each method not here, is the project's port's to
// answer.
type treeView struct {
	vcs.VCS
	dir        string   // the judged dir
	root, base string   // the project's root, and the base as its repo names it
	tree       string   // the tree-ish whose files dir holds
	files      []string // the tree's files
	own        []string // those of files that the project does not list
	prefix     string   // the project's path from the repo top; "." is the top
}

// viewOf is the view of project, whose root is root, for dir, which holds the
// files of tree and nothing else yet. An error when project cannot tell what
// changed between base and tree.
func viewOf(project vcs.VCS, root, base, tree, dir string) (treeView, error) {
	v := treeView{VCS: project, dir: dir, root: root, base: base, tree: tree}
	known := map[string]bool{}
	listed, _ := project.Files(root)
	for _, f := range listed {
		known[f] = true
	}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil // no dir: no files here, and Changed cannot tell below
		}
		rel, _ := filepath.Rel(dir, p)
		f := filepath.ToSlash(rel)
		v.files = append(v.files, f)
		if !known[f] {
			v.own = append(v.own, f)
		}
		return nil
	})
	_, err := v.Changed(dir, base)
	return v, err
}

// Changed asks each time it is called: the dir gets files beside the tree's,
// the project's ignored ones and what the tests write.
func (v treeView) Changed(root, rev string) ([]string, error) {
	if root != v.dir {
		return v.VCS.Changed(root, rev)
	}
	return v.ChangedIn(v.root, v.base, v.tree, v.dir)
}

// Differs is false for a file that neither the base nor the tree has: a
// change, but one git's diff does not name. It is false too for one that the
// dir has with the base's bytes: git can name that for its line endings. An
// error when git cannot list the changes, or cannot read the file at the base.
func (v treeView) Differs(root, rev, name string) (bool, error) {
	if root != v.dir {
		return v.VCS.Differs(root, rev, name)
	}
	changed, err := v.Changed(root, rev)
	if err != nil || !slices.Contains(changed, name) {
		return false, err
	}
	was, err := v.File(root, rev, name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, vcs.ErrNoFile) {
		return false, err
	}
	if !slices.Contains(v.files, name) {
		return err == nil, nil
	}
	now, _ := os.ReadFile(filepath.Join(v.dir, name))
	return err != nil || string(now) != string(was), nil
}

func (v treeView) File(root, rev, name string) ([]byte, error) {
	if root != v.dir {
		return v.VCS.File(root, rev, name)
	}
	return v.VCS.File(v.root, v.base, name)
}

func (v treeView) Files(root string) ([]string, bool) {
	if root != v.dir {
		return v.VCS.Files(root)
	}
	return v.files, true
}

func (v treeView) Knows(root, rev string) bool {
	return root == v.dir || v.VCS.Knows(root, rev)
}

// IgnoredBy matches the project's files, and one by one those only the tree
// has, by its path from the repo top, where a path pattern counts from. A
// file only the project has can be in it: the judged dir has none.
func (v treeView) IgnoredBy(root, patterns string) map[string]bool {
	if root != v.dir {
		return v.VCS.IgnoredBy(root, patterns)
	}
	set := map[string]bool{}
	if patterns == "" {
		return set
	}
	maps.Copy(set, v.VCS.IgnoredBy(v.root, patterns))
	for _, f := range v.own {
		if v.Excludes(patterns, filepath.ToSlash(filepath.Join(v.prefix, f))) {
			set[f] = true
		}
	}
	return set
}
