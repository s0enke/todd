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
// A dir that holds a change is given as its other files. None when git cannot
// tell the changes: one of them would get into the base.
func (v treeView) Ignored(root string) []string {
	if root != v.dir {
		return v.VCS.Ignored(root)
	}
	changed, ok := v.Changed(root, v.base)
	if !ok {
		return nil
	}
	var ignored []string
	for _, p := range v.VCS.Ignored(v.root) {
		if _, err := os.Lstat(filepath.Join(v.dir, p)); err != nil {
			continue // not copied there: the dir has no such path
		}
		in := strings.TrimSuffix(p, "/") + "/"
		if !slices.ContainsFunc(changed, func(f string) bool { return strings.HasPrefix(f+"/", in) }) {
			ignored = append(ignored, p)
			continue
		}
		_ = filepath.WalkDir(filepath.Join(v.dir, p), func(at string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil // a vendor folder is not copied: it has no path here
			}
			rel, _ := filepath.Rel(v.dir, at)
			if f := filepath.ToSlash(rel); !slices.Contains(changed, f) {
				ignored = append(ignored, f)
			}
			return nil
		})
	}
	return ignored
}
