package runner

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/toddignore"
)

// ShadowCopy copies the project root (without .git, a directory or, in a
// linked worktree, a file: #135) to a new temp folder. The caller removes
// it. vendor, if given, is a folder the exec prefix mounts: not copied
// (#287).
func ShadowCopy(root string, vendor ...string) (string, error) {
	dst, err := os.MkdirTemp("", "todd-shadow-")
	if err != nil {
		return "", err
	}
	err = CopyTree(root, dst, vendor...)
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

// CopyTree copies src, a folder or a file, to dst as shadowCopy does, but
// what src's .toddignore lists (Q78).
func CopyTree(src, dst string, vendor ...string) error {
	listed := toddignore.Listed(src)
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
		case listed[filepath.ToSlash(rel)]: // a file: git lists no directory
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

// ShadowWith copies root to a new shadow copy, with each of files (relative
// path -> content) set, and vendor (VendorOf) left out. The caller removes it.
func ShadowWith(root string, files map[string]string, vendor ...string) (shadow, problem string) {
	shadow, err := ShadowCopy(root, vendor...)
	if err != nil {
		return "", "todd could not copy the project to run the tests (" + err.Error() + ")"
	}
	for file, content := range files {
		path := filepath.Join(shadow, file)
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err == nil {
			err = os.WriteFile(path, []byte(content), 0o644)
		}
		if err != nil {
			_ = os.RemoveAll(shadow)
			return "", "todd could not write the shadow copy (" + err.Error() + ")"
		}
	}
	return shadow, ""
}

// WriteFiles writes files (relative path -> content) into dir.
func WriteFiles(dir string, files map[string][]byte) error {
	for name, content := range files {
		path := filepath.Join(dir, name)
		_ = os.MkdirAll(filepath.Dir(path), 0o755) // a failure fails WriteFile right after (#453)
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
