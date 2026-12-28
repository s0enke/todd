package check

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ReadTree writes the base, whatever tree is asked for in the judged dir.
func (v treeView) ReadTree(root, tree, dir string) (string, error) {
	if root != v.dir {
		return v.VCS.ReadTree(root, tree, dir)
	}
	return v.VCS.ReadTree(v.root, v.base, dir)
}

// Ignored are the project's ignored paths, which todd copies into the judged
// dir, without the changes there: the tree's ignore files do not name those.
// A path the dir lacks, or has only behind a link, was not copied there: it is
// left out. A dir that holds a change is given as its other files. None, and
// an error, when git cannot list the changes, as one of them would get into the
// base, or cannot list the ignored paths.
func (v treeView) Ignored(root string) ([]string, error) {
	if root != v.dir {
		return v.VCS.Ignored(root)
	}
	changed, err := v.Changed(root, v.base)
	if err != nil {
		return nil, err
	}
	paths, err := v.VCS.Ignored(v.root)
	if err != nil {
		return nil, err
	}
	var ignored []string
	for _, p := range paths {
		if !holds(v.dir, p) {
			continue // a vendor folder, or one todd could not copy
		}
		in := strings.TrimSuffix(p, "/") + "/"
		if !slices.ContainsFunc(changed, func(f string) bool { return strings.HasPrefix(f+"/", in) }) {
			ignored = append(ignored, p)
			continue
		}
		_ = filepath.WalkDir(filepath.Join(v.dir, p), func(at string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil // a folder that cannot be read has no files here
			}
			rel, _ := filepath.Rel(v.dir, at)
			if f := filepath.ToSlash(rel); !slices.Contains(changed, f) {
				ignored = append(ignored, f)
			}
			return nil
		})
	}
	return ignored, nil
}

// holds says whether dir has path, a link too, with no link above it.
func holds(dir, path string) bool {
	for at := filepath.Dir(path); at != "."; at = filepath.Dir(at) {
		if fi, err := os.Lstat(filepath.Join(dir, at)); err != nil || !fi.IsDir() {
			return false
		}
	}
	_, err := os.Lstat(filepath.Join(dir, path))
	return err == nil
}
