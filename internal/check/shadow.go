package check

import (
	"io/fs"
	"os"
	"path/filepath"
)

// shadowCopy copies the project root (without .git, a directory or, in a
// linked worktree, a file: #135) to a new temp folder. The caller removes
// it. vendor, if given, is a folder the exec prefix mounts: not copied
// (#287).
func shadowCopy(root string, vendor ...string) (string, error) {
	dst, err := os.MkdirTemp("", "todd-shadow-")
	if err != nil {
		return "", err
	}
	err = copyTree(root, dst, vendor...)
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

// copyTree copies src, a folder or a file, to dst as shadowCopy does.
func copyTree(src, dst string, vendor ...string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && d.Name() == ".git":
			return filepath.SkipDir
		case d.Name() == ".git": // a linked worktree's gitdir file: skip it
		case len(vendor) > 0 && rel == vendor[0]: // a folder or a link to one
			if d.IsDir() {
				return filepath.SkipDir
			}
		case d.IsDir():
			return os.MkdirAll(target, info.Mode().Perm()|0o700)
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil // sockets, devices: skip
	})
}
