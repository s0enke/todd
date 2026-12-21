package runner

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/s0enke/todd/internal/toddignore"
	"github.com/s0enke/todd/internal/vcs"
)

// ShadowCopy copies the project root (without .git, a directory or, in a
// linked worktree, a file: #135) to a new temp folder. The caller removes
// it. vendor, if given, is a folder the exec prefix mounts: not copied
// (#287).
func ShadowCopy(vcs vcs.VCS, root string, vendor ...string) (string, error) {
	dst, err := os.MkdirTemp("", "todd-shadow-")
	if err != nil {
		return "", err
	}
	err = CopyTree(vcs, root, dst, vendor...)
	if err != nil {
		_ = os.RemoveAll(dst)
		return "", err
	}
	return dst, nil
}

// CopyTree copies src, a folder or a file, to dst as shadowCopy does, but
// what src's .toddignore lists (Q78).
func CopyTree(vcs vcs.VCS, src, dst string, vendor ...string) error {
	abs, _ := filepath.Abs(src) // ponytail: no working dir; the walk reports it
	return copyFS(os.DirFS(filepath.Dir(abs)), filepath.Base(abs), dst, toddignore.Listed(vcs, src), vendor...)
}

// copyFS is CopyTree of name in fsys (#453): a seam for the read errors a
// real tree gives only in a race or to a non-root user. The root is
// Lstat'ed, as fs.WalkDir would follow a link there.
func copyFS(fsys fs.FS, name, dst string, listed map[string]bool, vendor ...string) error {
	visit := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(name, path)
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
			link, err := fs.ReadLink(fsys, path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case d.Type().IsRegular():
			b, err := fs.ReadFile(fsys, path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, b, info.Mode().Perm())
		}
		return nil // sockets, devices: skip
	}
	info, err := fs.Lstat(fsys, name)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return visit(name, fs.FileInfoToDirEntry(info), nil)
	}
	return fs.WalkDir(fsys, name, visit)
}

// ShadowWith copies root to a new shadow copy, with each of files (relative
// path -> content) set or, for Removed, removed, and vendor (VendorOf) left out. The caller removes it.
// It removes first, then writes, each in sorted order, so no step reads map
// order and a parent sorts before its child (roborev 2113). Nothing goes through
// a link (#1534): a file under a link in the shadow is a problem before
// any change, and a file that is a link is set as a regular file.
func ShadowWith(vcs vcs.VCS, root string, files map[string]string, vendor ...string) (shadow, problem string) {
	shadow, err := ShadowCopy(vcs, root, vendor...)
	if err != nil {
		return "", "todd could not copy the project to run the tests (" + err.Error() + ")"
	}
	for _, file := range slices.Sorted(maps.Keys(files)) {
		if dir := linkAbove(shadow, file); dir != "" {
			_ = os.RemoveAll(shadow)
			return "", "todd could not write the shadow copy: " + file + " is under a link (" + dir + "), and todd sets no file back through a link. Replace " + dir + " with a file or directory that is no link (as at the last green; a directory if it was a link then), and repeat the edit"
		}
	}
	for _, removals := range []bool{true, false} {
		for _, file := range slices.Sorted(maps.Keys(files)) {
			if (files[file] == Removed) != removals {
				continue
			}
			if fi, err := os.Lstat(filepath.Join(shadow, file)); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
				if err := unlink(filepath.Join(shadow, file)); err != nil {
					_ = os.RemoveAll(shadow)
					return "", "todd could not write the shadow copy (" + err.Error() + ")"
				}
			}
			if err := WriteContent(filepath.Join(shadow, file), files[file]); err != nil {
				_ = os.RemoveAll(shadow)
				return "", "todd could not write the shadow copy (" + err.Error() + ")"
			}
		}
	}
	return shadow, ""
}

// unlink removes a link ShadowWith replaces: a seam for the failure a test
// can't make with a real tree (the shadow's directories are always
// writable to its owner).
var unlink = os.Remove

// linkAbove is the first directory of file's path in shadow, from file up,
// that is a link; "" with none.
func linkAbove(shadow, file string) string {
	for dir := filepath.Dir(file); dir != "."; dir = filepath.Dir(dir) {
		if fi, err := os.Lstat(filepath.Join(shadow, dir)); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
			return dir
		}
	}
	return ""
}

// Removed, as a file's content in a files map, means the file is removed
// (#1224): no source file holds a NUL. Only WriteContent writes it, as a
// removal.
const Removed = "\x00todd:removed"

// WriteContent writes content, a files-map value, to path, or removes the
// file for Removed.
func WriteContent(path, content string) error {
	if content == Removed {
		if err := os.Remove(path); !os.IsNotExist(err) && !errors.Is(err, syscall.ENOTDIR) {
			return err
		}
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755) // a failure fails WriteFile right after (#453)
	return os.WriteFile(path, []byte(content), 0o644)
}

// WriteFiles writes files (relative path -> content) into dir. It cannot
// remove a file: Removed is an error, so the marker is never written.
func WriteFiles(dir string, files map[string][]byte) error {
	for name, content := range files {
		path := filepath.Join(dir, name)
		if string(content) == Removed {
			return &fs.PathError{Op: "write", Path: path, Err: fs.ErrInvalid}
		}
		_ = os.MkdirAll(filepath.Dir(path), 0o755) // a failure fails WriteFile right after (#453)
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}
